package main

import (
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const header = "old_user_id,new_user_id,quota,bonus_quota,paid_quota"

type wallet struct {
	oldID, newID      int64
	quota, bonusQuota int64
	balance, bonus    decimal.Decimal
	alreadyApplied    bool
}

func main() {
	input := flag.String("input", "", "必填，UTF-8 CSV 文件路径，使用 - 从标准输入读取")
	rate := flag.String("quota-per-unit", "", "必填，旧系统实际 QuotaPerUnit，使用正十进制数")
	check := flag.Bool("check", false, "只读核对目标 PostgreSQL 的用户、余额和导入记录")
	apply := flag.Bool("apply", false, "整批提交并创建或复用 new_api_wallet_imports 导入记录表")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), `用法：import-wallet --input wallets.csv --quota-per-unit 数值 [--check | --apply]
CSV 表头：`+header+`
每行显式指定一对新旧用户 ID 和旧库整数额度，两个分项均为零时将总额度归入实充。
金额须能精确写入 DECIMAL(20,8)。默认离线转换，标准输出为 CSV 明细，标准错误为汇总。
--check 和 --apply 从 WALLET_IMPORT_DSN 读取目标库连接串。首次导入要求目标用户各项余额和冻结金额均为零。
重复导入相同记录时跳过该用户。映射、额度或换算率冲突时整批失败。`)
		flag.PrintDefaults()
	}
	flag.Parse()
	if *input == "" || *rate == "" || (*check && *apply) || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*input, *rate, *check, *apply); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path, rate string, check, apply bool) error {
	unit, err := decimal.NewFromString(rate)
	if err != nil || strings.ContainsAny(rate, "eE") || !unit.IsPositive() {
		return errors.New("--quota-per-unit 须为正十进制数")
	}
	input := os.Stdin
	if path != "-" {
		input, err = os.Open(path)
		if err != nil {
			return err
		}
		defer input.Close()
	}
	wallets, err := readWallets(input, unit)
	if err != nil {
		return err
	}
	mode := "offline"
	if check || apply {
		mode = "check"
		if apply {
			mode = "apply"
		}
		if err := importWallets(context.Background(), os.Getenv("WALLET_IMPORT_DSN"), wallets, unit, apply); err != nil {
			return err
		}
	}
	return report(os.Stdout, os.Stderr, wallets, unit, mode)
}

func readWallets(input io.Reader, unit decimal.Decimal) ([]wallet, error) {
	reader := csv.NewReader(input)
	columns, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("读取 CSV 表头失败：%w", err)
	}
	columns[0] = strings.TrimPrefix(columns[0], "\ufeff")
	if !slices.Equal(columns, strings.Split(header, ",")) {
		return nil, fmt.Errorf("CSV 表头须为 %s", header)
	}
	var wallets []wallet
	oldIDs := make(map[int64]bool)
	newIDs := make(map[int64]bool)
	limit := decimal.New(1, 12)
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := reader.FieldPos(0)
		var item wallet
		var paid int64
		for index, field := range []*int64{&item.oldID, &item.newID, &item.quota, &item.bonusQuota, &paid} {
			*field, err = strconv.ParseInt(strings.TrimSpace(record[index]), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("第 %d 行 %s 须为整数：%w", line, columns[index], err)
			}
		}
		if item.oldID <= 0 || item.newID <= 0 || oldIDs[item.oldID] || newIDs[item.newID] {
			return nil, fmt.Errorf("第 %d 行用户 ID 须为正整数且一一对应", line)
		}
		oldIDs[item.oldID], newIDs[item.newID] = true, true
		if item.bonusQuota == 0 && paid == 0 {
			paid = item.quota
		}
		totalQuota := decimal.NewFromInt(item.quota)
		bonusQuota := decimal.NewFromInt(item.bonusQuota)
		if !bonusQuota.Add(decimal.NewFromInt(paid)).Equal(totalQuota) {
			return nil, fmt.Errorf("第 %d 行分项之和与 quota 不符", line)
		}
		item.balance = totalQuota.DivRound(unit, 8)
		item.bonus = bonusQuota.DivRound(unit, 8)
		if !item.balance.Mul(unit).Equal(totalQuota) || !item.bonus.Mul(unit).Equal(bonusQuota) {
			return nil, fmt.Errorf("第 %d 行换算金额超过 8 位小数", line)
		}
		for _, amount := range []decimal.Decimal{item.balance, item.bonus, item.balance.Sub(item.bonus)} {
			if amount.Abs().GreaterThanOrEqual(limit) {
				return nil, fmt.Errorf("第 %d 行金额超出 DECIMAL(20,8) 范围", line)
			}
		}
		wallets = append(wallets, item)
	}
	if len(wallets) == 0 {
		return nil, errors.New("CSV 缺少用户数据")
	}
	return wallets, nil
}

func report(output, summary io.Writer, wallets []wallet, unit decimal.Decimal, mode string) error {
	writer := csv.NewWriter(output)
	if err := writer.Write([]string{"old_user_id", "new_user_id", "balance", "bonus_balance", "paid_balance", "status"}); err != nil {
		return err
	}
	var balance, bonus decimal.Decimal
	var skipped int
	for _, item := range wallets {
		status := mode
		if item.alreadyApplied {
			status = "skipped"
			skipped++
		} else {
			balance = balance.Add(item.balance)
			bonus = bonus.Add(item.bonus)
		}
		err := writer.Write([]string{
			strconv.FormatInt(item.oldID, 10), strconv.FormatInt(item.newID, 10),
			item.balance.StringFixed(8), item.bonus.StringFixed(8), item.balance.Sub(item.bonus).StringFixed(8), status,
		})
		if err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(summary, "mode=%s quota_per_unit=%s rows=%d skipped=%d balance=%s bonus_balance=%s paid_balance=%s\n",
		mode, unit, len(wallets), skipped, balance.StringFixed(8), bonus.StringFixed(8), balance.Sub(bonus).StringFixed(8))
	return err
}
