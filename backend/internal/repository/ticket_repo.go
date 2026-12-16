package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/lib/pq"
)

const ticketColumns = `
	id, user_id, title, category, request_id, order_number, model_name,
	occurred_at, status, assignee_id, version, closed_at,
	idempotency_key, request_hash, created_at, updated_at`

const qualifiedTicketColumns = `
	t.id, t.user_id, t.title, t.category, t.request_id, t.order_number, t.model_name,
	t.occurred_at, t.status, t.assignee_id, t.version, t.closed_at,
	t.idempotency_key, t.request_hash, t.created_at, t.updated_at`

type ticketRepository struct {
	db *sql.DB
}

var _ service.TicketRepository = (*ticketRepository)(nil)

func NewTicketRepository(db *sql.DB) service.TicketRepository {
	return &ticketRepository{db: db}
}

func (r *ticketRepository) Transaction(
	ctx context.Context,
	fn func(service.TicketStore) error,
) error {
	if r.db == nil {
		return errors.New("ticket repository database is nil")
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			_ = tx.Rollback()
			panic(recovered)
		}
	}()
	store := &sqlTicketStore{tx: tx}
	if err := fn(store); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ticketRepository) FindTicketByKey(
	ctx context.Context,
	userID int64,
	key string,
) (*domain.Ticket, error) {
	ticket, err := queryTicketByKey(ctx, r.db, userID, key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return ticket, err
}

func (r *ticketRepository) FindMessageByKey(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	senderID int64,
	key string,
) (*domain.TicketMessage, error) {
	query := `
		SELECT m.id, m.ticket_id, m.sender_id, m.sender_type, m.content,
		       m.idempotency_key, m.request_hash, m.created_at
		FROM ticket_messages m
		JOIN tickets t ON t.id = m.ticket_id
		WHERE m.ticket_id = $1 AND m.sender_id = $2 AND m.idempotency_key = $3`
	args := []any{ticketID, senderID, key}
	if !actor.IsAdmin {
		query += ` AND t.user_id = $4`
		args = append(args, actor.UserID)
	}
	message, err := scanTicketMessage(r.db.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return message, err
}

func (r *ticketRepository) GetTicket(
	ctx context.Context,
	actor domain.TicketActor,
	id int64,
) (*domain.Ticket, error) {
	return getTicketWithUnread(ctx, r.db, actor, id)
}

func (r *ticketRepository) ListTickets(
	ctx context.Context,
	actor domain.TicketActor,
	filter domain.TicketListFilter,
) ([]domain.Ticket, int64, error) {
	args := []any{actor.UserID}
	fromClause := `
		FROM tickets t
		LEFT JOIN ticket_reads r ON r.ticket_id = t.id AND r.user_id = $1`
	if actor.IsAdmin {
		fromClause += `
		LEFT JOIN users ru ON ru.id = t.user_id
		LEFT JOIN users au ON au.id = t.assignee_id
		LEFT JOIN LATERAL (
			SELECT m.sender_type, m.content
			FROM ticket_messages m
			WHERE m.ticket_id = t.id
			ORDER BY m.id DESC
			LIMIT 1
		) lm ON TRUE`
	}
	conditions := []string{"1=1"}
	if !actor.IsAdmin {
		conditions = append(conditions, "t.user_id = $1")
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf("t.status = $%d", len(args)))
	}
	if filter.Category != "" {
		args = append(args, filter.Category)
		conditions = append(conditions, fmt.Sprintf("t.category = $%d", len(args)))
	}
	if actor.IsAdmin && filter.UserID > 0 {
		args = append(args, filter.UserID)
		conditions = append(conditions, fmt.Sprintf("t.user_id = $%d", len(args)))
	}
	if filter.UnreadOnly {
		conditions = append(conditions, "t.version > COALESCE(r.version, 0)")
	}
	if filter.Keyword != "" {
		pattern := "%" + patternEscape(filter.Keyword) + "%"
		args = append(args, pattern)
		patternIndex := len(args)
		idCandidate := strings.TrimPrefix(filter.Keyword, "#")
		idValue, _ := strconv.ParseInt(idCandidate, 10, 64)
		args = append(args, idValue)
		idIndex := len(args)
		if actor.IsAdmin {
			conditions = append(conditions, fmt.Sprintf(
				`(t.title ILIKE $%d ESCAPE '\' OR t.id = $%d OR ru.username ILIKE $%d ESCAPE '\')`,
				patternIndex,
				idIndex,
				patternIndex,
			))
		} else {
			conditions = append(conditions, fmt.Sprintf(
				`(t.title ILIKE $%d ESCAPE '\' OR t.id = $%d)`,
				patternIndex,
				idIndex,
			))
		}
	}
	whereClause := " WHERE " + strings.Join(conditions, " AND ")

	var total int64
	countQuery := "SELECT COUNT(*)" + fromClause + whereClause
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectColumns := strings.TrimSpace(qualifiedTicketColumns) + `,
		(t.version > COALESCE(r.version, 0)) AS unread`
	if actor.IsAdmin {
		selectColumns += `,
			COALESCE(ru.username, '') AS user_name,
			CASE WHEN t.assignee_id = 0 THEN '' ELSE COALESCE(au.username, '') END AS assignee_name,
			COALESCE(lm.sender_type, '') AS preview_sender_type,
			COALESCE(lm.content, '') AS preview`
	}
	offset := (filter.Page - 1) * filter.PageSize
	args = append(args, filter.PageSize, offset)
	limitIndex := len(args) - 1
	offsetIndex := len(args)
	itemsQuery := "SELECT " + selectColumns + fromClause + whereClause +
		fmt.Sprintf(" ORDER BY t.updated_at DESC, t.id DESC LIMIT $%d OFFSET $%d", limitIndex, offsetIndex)

	rows, err := r.db.QueryContext(ctx, itemsQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.Ticket, 0, filter.PageSize)
	for rows.Next() {
		var ticket domain.Ticket
		if actor.IsAdmin {
			if err := scanTicketWithExtra(
				rows,
				&ticket,
				&ticket.UserName,
				&ticket.AssigneeName,
				&ticket.PreviewSenderType,
				&ticket.Preview,
			); err != nil {
				return nil, 0, err
			}
			ticket.Preview = domain.TicketPreviewExcerpt(ticket.Preview)
		} else {
			if err := scanTicketWithUnread(rows, &ticket); err != nil {
				return nil, 0, err
			}
		}
		items = append(items, ticket)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *ticketRepository) TicketStats(
	ctx context.Context,
	actor domain.TicketActor,
) (domain.TicketStats, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE t.status = 'pending'),
			COUNT(*) FILTER (WHERE t.status = 'processing'),
			COUNT(*) FILTER (WHERE t.status = 'waiting'),
			COUNT(*) FILTER (WHERE t.status = 'resolved'),
			COUNT(*) FILTER (WHERE t.status = 'closed'),
			COUNT(*),
			COUNT(*) FILTER (WHERE t.version > COALESCE(r.version, 0))
		FROM tickets t
		LEFT JOIN ticket_reads r ON r.ticket_id = t.id AND r.user_id = $1`
	args := []any{actor.UserID}
	if !actor.IsAdmin {
		query += ` WHERE t.user_id = $2`
		args = append(args, actor.UserID)
	}
	var stats domain.TicketStats
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&stats.Pending,
		&stats.Processing,
		&stats.Waiting,
		&stats.Resolved,
		&stats.Closed,
		&stats.All,
		&stats.Unread,
	)
	return stats, err
}

func (r *ticketRepository) UnreadCount(
	ctx context.Context,
	actor domain.TicketActor,
) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM tickets t
		LEFT JOIN ticket_reads r ON r.ticket_id = t.id AND r.user_id = $1
		WHERE t.version > COALESCE(r.version, 0)`
	args := []any{actor.UserID}
	if !actor.IsAdmin {
		query += ` AND t.user_id = $2`
		args = append(args, actor.UserID)
	}
	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *ticketRepository) GetTicketDetail(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	beforeID int64,
	limit int,
) (*domain.TicketDetail, error) {
	ticket, err := getTicketWithUnread(ctx, r.db, actor, ticketID)
	if err != nil {
		return nil, err
	}
	detail := &domain.TicketDetail{
		Ticket:   *ticket,
		Messages: make([]domain.TicketMessage, 0),
		Events:   make([]domain.TicketEvent, 0),
	}
	if actor.IsAdmin {
		requester, requesterErr := loadTicketRequester(ctx, r.db, ticket.UserID)
		if requesterErr != nil && !errors.Is(requesterErr, sql.ErrNoRows) {
			return nil, requesterErr
		}
		if requester != nil {
			detail.Requester = requester
		}
	}

	messageQuery := `
		SELECT m.id, m.ticket_id, m.sender_id, m.sender_type, m.content,
		       m.idempotency_key, m.request_hash, m.created_at,
		       COALESCE(u.username, '')
		FROM ticket_messages m
		LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.ticket_id = $1`
	messageArgs := []any{ticketID}
	if !actor.IsAdmin {
		messageQuery += ` AND m.sender_type <> 'note'`
	}
	if beforeID > 0 {
		messageArgs = append(messageArgs, beforeID)
		messageQuery += fmt.Sprintf(" AND m.id < $%d", len(messageArgs))
	}
	messageArgs = append(messageArgs, limit+1)
	messageQuery += fmt.Sprintf(" ORDER BY m.id DESC LIMIT $%d", len(messageArgs))

	rows, err := r.db.QueryContext(ctx, messageQuery, messageArgs...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var message domain.TicketMessage
		if err := scanTicketMessageWithSender(rows, &message); err != nil {
			rows.Close()
			return nil, err
		}
		if !actor.IsAdmin {
			message.SenderName = ""
		}
		message.Attachments = []domain.TicketAttachment{}
		detail.Messages = append(detail.Messages, message)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if len(detail.Messages) > limit {
		detail.HasMore = true
		detail.Messages = detail.Messages[:limit]
	}
	reverseTicketMessages(detail.Messages)

	if len(detail.Messages) > 0 {
		messageIDs := make([]int64, 0, len(detail.Messages))
		for i := range detail.Messages {
			messageIDs = append(messageIDs, detail.Messages[i].ID)
		}
		attachmentRows, attachmentErr := r.db.QueryContext(
			ctx,
			`SELECT id, ticket_id, message_id, name, content_type, size,
			        object_key, endpoint, bucket, expires_at, created_at
			 FROM ticket_attachments
			 WHERE message_id = ANY($1)
			 ORDER BY id ASC`,
			pq.Array(messageIDs),
		)
		if attachmentErr != nil {
			return nil, attachmentErr
		}
		attachmentsByMessage := make(map[int64][]domain.TicketAttachment, len(messageIDs))
		for attachmentRows.Next() {
			attachment, scanErr := scanTicketAttachment(attachmentRows)
			if scanErr != nil {
				attachmentRows.Close()
				return nil, scanErr
			}
			attachmentsByMessage[attachment.MessageID] = append(
				attachmentsByMessage[attachment.MessageID],
				*attachment,
			)
		}
		if err := attachmentRows.Err(); err != nil {
			attachmentRows.Close()
			return nil, err
		}
		attachmentRows.Close()
		for i := range detail.Messages {
			if items, ok := attachmentsByMessage[detail.Messages[i].ID]; ok {
				detail.Messages[i].Attachments = items
			}
		}
	}

	eventQuery := `
		SELECT id, ticket_id, actor_id, action, from_status, to_status,
		       assignee_id, created_at
		FROM ticket_events
		WHERE ticket_id = $1`
	if !actor.IsAdmin {
		eventQuery += ` AND action = 'status_changed'`
	}
	eventQuery += ` ORDER BY id DESC LIMIT $2`
	eventRows, err := r.db.QueryContext(
		ctx,
		eventQuery,
		ticketID,
		domain.TicketEventPageSize,
	)
	if err != nil {
		return nil, err
	}
	for eventRows.Next() {
		var event domain.TicketEvent
		if err := eventRows.Scan(
			&event.ID,
			&event.TicketID,
			&event.ActorID,
			&event.Action,
			&event.FromStatus,
			&event.ToStatus,
			&event.AssigneeID,
			&event.CreatedAt,
		); err != nil {
			eventRows.Close()
			return nil, err
		}
		detail.Events = append(detail.Events, event)
	}
	if err := eventRows.Err(); err != nil {
		eventRows.Close()
		return nil, err
	}
	eventRows.Close()
	reverseTicketEvents(detail.Events)
	return detail, nil
}

func (r *ticketRepository) GetTicketAttachment(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
	attachmentID int64,
) (*domain.TicketAttachment, error) {
	query := `
		SELECT a.id, a.ticket_id, a.message_id, a.name, a.content_type, a.size,
		       a.object_key, a.endpoint, a.bucket, a.expires_at, a.created_at
		FROM ticket_attachments a
		JOIN tickets t ON t.id = a.ticket_id`
	if !actor.IsAdmin {
		query += `
		JOIN ticket_messages m ON m.id = a.message_id`
	}
	query += ` WHERE a.id = $1 AND a.ticket_id = $2`
	args := []any{attachmentID, ticketID}
	if !actor.IsAdmin {
		query += ` AND t.user_id = $3 AND m.sender_type <> 'note'`
		args = append(args, actor.UserID)
	}
	attachment, err := scanTicketAttachment(r.db.QueryRowContext(ctx, query, args...))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrTicketNotFound
		}
		return nil, err
	}
	return attachment, nil
}

func (r *ticketRepository) CountStoredObjects(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ticket_stored_objects`).Scan(&count)
	return count, err
}

func (r *ticketRepository) CreateStoredObject(
	ctx context.Context,
	object *domain.TicketStoredObject,
) error {
	err := r.db.QueryRowContext(
		ctx,
		`INSERT INTO ticket_stored_objects (object_key, endpoint, bucket, created_at, expires_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		object.ObjectKey,
		object.Endpoint,
		object.Bucket,
		object.CreatedAt,
		object.ExpiresAt,
	).Scan(&object.ID)
	if err != nil {
		if isUniqueConstraintViolation(err) {
			return domain.ErrTicketConflict
		}
		return err
	}
	return nil
}

func (r *ticketRepository) ListDueStoredObjects(
	ctx context.Context,
	now time.Time,
	afterID int64,
	limit int,
) ([]domain.TicketStoredObject, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, object_key, endpoint, bucket, created_at, expires_at
		 FROM ticket_stored_objects
		 WHERE id > $1
		   AND (
		     expires_at <= $2
		     OR (
		       created_at <= $3
		       AND NOT EXISTS (
		         SELECT 1 FROM ticket_attachments a
		         WHERE a.object_key = ticket_stored_objects.object_key
		       )
		     )
		   )
		 ORDER BY id ASC
		 LIMIT $4`,
		afterID,
		now,
		now.Add(-domain.TicketStorageOrphanGrace),
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	objects := make([]domain.TicketStoredObject, 0, limit)
	for rows.Next() {
		var object domain.TicketStoredObject
		if err := rows.Scan(
			&object.ID,
			&object.ObjectKey,
			&object.Endpoint,
			&object.Bucket,
			&object.CreatedAt,
			&object.ExpiresAt,
		); err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	return objects, rows.Err()
}

func (r *ticketRepository) CompleteObjectDeletion(
	ctx context.Context,
	objectID int64,
	objectKey string,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE ticket_attachments SET object_key = '' WHERE object_key = $1`,
		objectKey,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM ticket_stored_objects WHERE id = $1`,
		objectID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *ticketRepository) DeleteClosedTickets(
	ctx context.Context,
	closedBeforeUnix int64,
	batchSize int,
) (int64, error) {
	if batchSize <= 0 {
		batchSize = 100
	}
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		result, err := r.db.ExecContext(
			ctx,
			`WITH doomed AS (
				SELECT id
				FROM tickets
				WHERE status = 'closed' AND closed_at > 0 AND closed_at < $1
				ORDER BY id ASC
				LIMIT $2
				FOR UPDATE SKIP LOCKED
			)
			DELETE FROM tickets
			WHERE id IN (SELECT id FROM doomed)`,
			closedBeforeUnix,
			batchSize,
		)
		if err != nil {
			return total, err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return total, err
		}
		total += affected
		if affected < int64(batchSize) {
			return total, nil
		}
	}
}

func (r *ticketRepository) ListActiveAdmins(
	ctx context.Context,
) ([]domain.TicketUser, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, COALESCE(username, ''), email, role, status
		 FROM users
		 WHERE role = 'admin' AND status = 'active' AND deleted_at IS NULL
		 ORDER BY COALESCE(NULLIF(username, ''), email), id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	admins := make([]domain.TicketUser, 0)
	for rows.Next() {
		var user domain.TicketUser
		if err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.Role,
			&user.Status,
		); err != nil {
			return nil, err
		}
		admins = append(admins, user)
	}
	return admins, rows.Err()
}

type sqlTicketStore struct {
	tx *sql.Tx
}

var _ service.TicketStore = (*sqlTicketStore)(nil)

func (s *sqlTicketStore) LockUser(
	ctx context.Context,
	userID int64,
) (*domain.TicketUser, error) {
	var user domain.TicketUser
	err := s.tx.QueryRowContext(
		ctx,
		`SELECT id, COALESCE(username, ''), email, role, status
		 FROM users
		 WHERE id = $1 AND deleted_at IS NULL
		 FOR UPDATE`,
		userID,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *sqlTicketStore) GetTicketByKey(
	ctx context.Context,
	userID int64,
	key string,
) (*domain.Ticket, error) {
	ticket, err := queryTicketByKey(ctx, s.tx, userID, key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return ticket, err
}

func (s *sqlTicketStore) CountOpenTickets(
	ctx context.Context,
	userID int64,
) (int, error) {
	var count int
	err := s.tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*)
		 FROM tickets
		 WHERE user_id = $1 AND status IN ('pending', 'processing', 'waiting')`,
		userID,
	).Scan(&count)
	return count, err
}

func (s *sqlTicketStore) InsertTicket(
	ctx context.Context,
	ticket *domain.Ticket,
) error {
	err := s.tx.QueryRowContext(
		ctx,
		`INSERT INTO tickets (
			user_id, title, category, request_id, order_number, model_name,
			occurred_at, status, assignee_id, version, closed_at,
			idempotency_key, request_hash, created_at, updated_at
		 ) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		 ) RETURNING id`,
		ticket.UserID,
		ticket.Title,
		ticket.Category,
		ticket.RequestID,
		ticket.OrderNumber,
		ticket.ModelName,
		ticket.OccurredAt,
		ticket.Status,
		ticket.AssigneeID,
		ticket.Version,
		ticket.ClosedAt,
		ticket.IdempotencyKey,
		ticket.RequestHash,
		ticket.CreatedAt,
		ticket.UpdatedAt,
	).Scan(&ticket.ID)
	if err != nil {
		if isUniqueConstraintViolation(err) {
			return domain.ErrTicketConflict
		}
		return err
	}
	return nil
}

func (s *sqlTicketStore) InsertMessage(
	ctx context.Context,
	message *domain.TicketMessage,
) error {
	err := s.tx.QueryRowContext(
		ctx,
		`INSERT INTO ticket_messages (
			ticket_id, sender_id, sender_type, content,
			idempotency_key, request_hash, created_at
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id`,
		message.TicketID,
		message.SenderID,
		message.SenderType,
		message.Content,
		message.IdempotencyKey,
		message.RequestHash,
		message.CreatedAt,
	).Scan(&message.ID)
	if err != nil {
		if isUniqueConstraintViolation(err) {
			return domain.ErrTicketConflict
		}
		return err
	}
	return nil
}

func (s *sqlTicketStore) InsertAttachment(
	ctx context.Context,
	attachment *domain.TicketAttachment,
) error {
	err := s.tx.QueryRowContext(
		ctx,
		`INSERT INTO ticket_attachments (
			ticket_id, message_id, name, content_type, size,
			object_key, endpoint, bucket, expires_at, created_at
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING id`,
		attachment.TicketID,
		attachment.MessageID,
		attachment.Name,
		attachment.ContentType,
		attachment.Size,
		attachment.ObjectKey,
		attachment.Endpoint,
		attachment.Bucket,
		attachment.ExpiresAt,
		attachment.CreatedAt,
	).Scan(&attachment.ID)
	return err
}

func (s *sqlTicketStore) UpsertReadVersion(
	ctx context.Context,
	ticketID int64,
	userID int64,
	version int64,
) error {
	_, err := s.tx.ExecContext(
		ctx,
		`INSERT INTO ticket_reads (ticket_id, user_id, version, updated_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (ticket_id, user_id)
		 DO UPDATE SET
		   version = GREATEST(ticket_reads.version, EXCLUDED.version),
		   updated_at = NOW()`,
		ticketID,
		userID,
		version,
	)
	return err
}

func (s *sqlTicketStore) GetMessageByKey(
	ctx context.Context,
	ticketID int64,
	senderID int64,
	key string,
) (*domain.TicketMessage, error) {
	message, err := scanTicketMessage(s.tx.QueryRowContext(
		ctx,
		`SELECT id, ticket_id, sender_id, sender_type, content,
		        idempotency_key, request_hash, created_at
		 FROM ticket_messages
		 WHERE ticket_id = $1 AND sender_id = $2 AND idempotency_key = $3`,
		ticketID,
		senderID,
		key,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return message, err
}

func (s *sqlTicketStore) GetTicketForUpdate(
	ctx context.Context,
	actor domain.TicketActor,
	ticketID int64,
) (*domain.Ticket, error) {
	query := "SELECT " + strings.TrimSpace(ticketColumns) + " FROM tickets WHERE id = $1"
	args := []any{ticketID}
	if !actor.IsAdmin {
		query += " AND user_id = $2"
		args = append(args, actor.UserID)
	}
	query += " FOR UPDATE"
	ticket, err := scanTicket(s.tx.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

func (s *sqlTicketStore) UpdateTicket(
	ctx context.Context,
	ticket *domain.Ticket,
	expectedVersion int64,
) error {
	result, err := s.tx.ExecContext(
		ctx,
		`UPDATE tickets
		 SET status = $1,
		     assignee_id = $2,
		     version = $3,
		     closed_at = $4,
		     updated_at = $5
		 WHERE id = $6 AND version = $7`,
		ticket.Status,
		ticket.AssigneeID,
		ticket.Version,
		ticket.ClosedAt,
		ticket.UpdatedAt,
		ticket.ID,
		expectedVersion,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return domain.ErrTicketConflict
	}
	return nil
}

func (s *sqlTicketStore) InsertEvent(
	ctx context.Context,
	event *domain.TicketEvent,
) error {
	err := s.tx.QueryRowContext(
		ctx,
		`INSERT INTO ticket_events (
			ticket_id, actor_id, action, from_status, to_status, assignee_id, created_at
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id`,
		event.TicketID,
		event.ActorID,
		event.Action,
		event.FromStatus,
		event.ToStatus,
		event.AssigneeID,
		event.CreatedAt,
	).Scan(&event.ID)
	return err
}

type ticketQueryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func queryTicketByKey(
	ctx context.Context,
	queryer ticketQueryer,
	userID int64,
	key string,
) (*domain.Ticket, error) {
	query := "SELECT " + strings.TrimSpace(ticketColumns) + `
		FROM tickets
		WHERE user_id = $1 AND idempotency_key = $2`
	ticket, err := scanTicket(queryer.QueryRowContext(ctx, query, userID, key))
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

func getTicketWithUnread(
	ctx context.Context,
	queryer ticketQueryer,
	actor domain.TicketActor,
	ticketID int64,
) (*domain.Ticket, error) {
	query := "SELECT " + strings.TrimSpace(qualifiedTicketColumns) + `,
		(t.version > COALESCE(r.version, 0)) AS unread
		FROM tickets t
		LEFT JOIN ticket_reads r ON r.ticket_id = t.id AND r.user_id = $1
		WHERE t.id = $2`
	args := []any{actor.UserID, ticketID}
	if !actor.IsAdmin {
		query += " AND t.user_id = $1"
	}
	var ticket domain.Ticket
	err := scanTicketWithUnread(queryer.QueryRowContext(ctx, query, args...), &ticket)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func loadTicketRequester(
	ctx context.Context,
	queryer ticketQueryer,
	userID int64,
) (*domain.TicketRequester, error) {
	var requester domain.TicketRequester
	err := queryer.QueryRowContext(
		ctx,
		`SELECT id, COALESCE(username, ''), email FROM users WHERE id = $1`,
		userID,
	).Scan(&requester.ID, &requester.Username, &requester.Email)
	if err != nil {
		return nil, err
	}
	return &requester, nil
}

func scanTicket(scanner interface{ Scan(dest ...any) error }) (*domain.Ticket, error) {
	var ticket domain.Ticket
	err := scanner.Scan(
		&ticket.ID,
		&ticket.UserID,
		&ticket.Title,
		&ticket.Category,
		&ticket.RequestID,
		&ticket.OrderNumber,
		&ticket.ModelName,
		&ticket.OccurredAt,
		&ticket.Status,
		&ticket.AssigneeID,
		&ticket.Version,
		&ticket.ClosedAt,
		&ticket.IdempotencyKey,
		&ticket.RequestHash,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func scanTicketWithUnread(
	scanner interface{ Scan(dest ...any) error },
	ticket *domain.Ticket,
) error {
	return scanner.Scan(
		&ticket.ID,
		&ticket.UserID,
		&ticket.Title,
		&ticket.Category,
		&ticket.RequestID,
		&ticket.OrderNumber,
		&ticket.ModelName,
		&ticket.OccurredAt,
		&ticket.Status,
		&ticket.AssigneeID,
		&ticket.Version,
		&ticket.ClosedAt,
		&ticket.IdempotencyKey,
		&ticket.RequestHash,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
		&ticket.Unread,
	)
}

func scanTicketWithExtra(
	scanner interface{ Scan(dest ...any) error },
	ticket *domain.Ticket,
	extra ...any,
) error {
	dest := []any{
		&ticket.ID,
		&ticket.UserID,
		&ticket.Title,
		&ticket.Category,
		&ticket.RequestID,
		&ticket.OrderNumber,
		&ticket.ModelName,
		&ticket.OccurredAt,
		&ticket.Status,
		&ticket.AssigneeID,
		&ticket.Version,
		&ticket.ClosedAt,
		&ticket.IdempotencyKey,
		&ticket.RequestHash,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
		&ticket.Unread,
	}
	dest = append(dest, extra...)
	return scanner.Scan(dest...)
}

func scanTicketMessage(scanner interface{ Scan(dest ...any) error }) (*domain.TicketMessage, error) {
	var message domain.TicketMessage
	err := scanner.Scan(
		&message.ID,
		&message.TicketID,
		&message.SenderID,
		&message.SenderType,
		&message.Content,
		&message.IdempotencyKey,
		&message.RequestHash,
		&message.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func scanTicketMessageWithSender(
	scanner interface{ Scan(dest ...any) error },
	message *domain.TicketMessage,
) error {
	return scanner.Scan(
		&message.ID,
		&message.TicketID,
		&message.SenderID,
		&message.SenderType,
		&message.Content,
		&message.IdempotencyKey,
		&message.RequestHash,
		&message.CreatedAt,
		&message.SenderName,
	)
}

func scanTicketAttachment(
	scanner interface{ Scan(dest ...any) error },
) (*domain.TicketAttachment, error) {
	var attachment domain.TicketAttachment
	err := scanner.Scan(
		&attachment.ID,
		&attachment.TicketID,
		&attachment.MessageID,
		&attachment.Name,
		&attachment.ContentType,
		&attachment.Size,
		&attachment.ObjectKey,
		&attachment.Endpoint,
		&attachment.Bucket,
		&attachment.ExpiresAt,
		&attachment.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &attachment, nil
}

func reverseTicketMessages(items []domain.TicketMessage) {
	for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
		items[left], items[right] = items[right], items[left]
	}
}

func reverseTicketEvents(items []domain.TicketEvent) {
	for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
		items[left], items[right] = items[right], items[left]
	}
}

func patternEscape(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}
