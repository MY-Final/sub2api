import { describe, expect, it } from 'vitest'
import {
  CSV_UTF8_BOM,
  buildCsvContent,
  buildCsvFilename,
  escapeCsvCell,
  guardCsvFormula,
  parseContentDispositionFilename,
} from '@/utils/csv'

describe('csv utils', () => {
  it('guards formula-prefixed text after leading whitespace', () => {
    expect(guardCsvFormula('=SUM(A1:A2)')).toBe("'=SUM(A1:A2)")
    expect(guardCsvFormula('+1+1')).toBe("'+1+1")
    expect(guardCsvFormula('-1')).toBe("'-1")
    expect(guardCsvFormula('@cmd')).toBe("'@cmd")
    expect(guardCsvFormula('  =cmd')).toBe("'  =cmd")
    expect(guardCsvFormula('value = 1')).toBe('value = 1')
    expect(guardCsvFormula(' 123')).toBe(' 123')
    expect(guardCsvFormula('   ')).toBe('   ')
    expect(guardCsvFormula('')).toBe('')
  })

  it('escapes RFC 4180 cells and only guards string values', () => {
    expect(escapeCsvCell(null)).toBe('')
    expect(escapeCsvCell(undefined)).toBe('')
    expect(escapeCsvCell(-12.5)).toBe('-12.5')
    expect(escapeCsvCell(0)).toBe('0')
    expect(escapeCsvCell('plain')).toBe('plain')
    expect(escapeCsvCell('a,b')).toBe('"a,b"')
    expect(escapeCsvCell('say "hi"')).toBe('"say ""hi"""')
    expect(escapeCsvCell('line1\nline2')).toBe('"line1\nline2"')
    expect(escapeCsvCell('=cmd,"x"')).toBe('"\'=cmd,""x"""')
  })

  it('builds BOM-prefixed CRLF CSV content', () => {
    const content = buildCsvContent(
      ['id', 'name', 'note'],
      [
        [1, '=SUM(A1:A2)', 'a,b'],
        [2, '正常值', 'line1\r\nline2'],
      ],
    )

    expect(content.startsWith(CSV_UTF8_BOM)).toBe(true)
    expect(content.slice(1)).toBe(
      'id,name,note\r\n' +
        "1,'=SUM(A1:A2),\"a,b\"\r\n" +
        '2,正常值,"line1\r\nline2"\r\n',
    )
  })

  it('builds filenames with list name and UTC timestamp', () => {
    const fixed = new Date(Date.UTC(2026, 11, 17, 1, 2, 3))
    expect(buildCsvFilename('orders', fixed)).toBe('orders-20261217-010203.csv')
    expect(buildCsvFilename('  My List  ', fixed)).toBe('My-List-20261217-010203.csv')
    expect(buildCsvFilename('人工充值', fixed)).toBe('export-20261217-010203.csv')
  })

  it('parses content-disposition filenames', () => {
    expect(
      parseContentDispositionFilename('attachment; filename=manual-credits-20261216-000000.csv'),
    ).toBe('manual-credits-20261216-000000.csv')
    expect(parseContentDispositionFilename('attachment; filename="manual credits.csv"')).toBe(
      'manual credits.csv',
    )
    expect(
      parseContentDispositionFilename(
        "attachment; filename*=UTF-8''%E4%BA%BA%E5%B7%A5%E5%85%85%E5%80%BC.csv",
      ),
    ).toBe('人工充值.csv')
    expect(
      parseContentDispositionFilename(
        "attachment; filename*=UTF-8''bad%ZZ; filename=fallback.csv",
      ),
    ).toBe('fallback.csv')
    expect(parseContentDispositionFilename('')).toBe('')
    expect(parseContentDispositionFilename(null)).toBe('')
  })
})
