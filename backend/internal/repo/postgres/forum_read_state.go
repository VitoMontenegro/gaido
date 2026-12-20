package postgres

import (
	"context"
)

type TopicUnreadState struct {
	UnreadCount       int
	FirstUnreadPostID int64
}

// ForumUnreadCountsForUser повертає кількість тем із новими повідомленнями по кожному форуму одним SQL-запитом.
// Нові користувачі стартують від дати реєстрації (users.created_at), власні повідомлення прочитані автоматично.
func (r *ForumRepo) ForumUnreadCountsForUser(ctx context.Context, userID int64) (map[int64]int, error) {
	out := map[int64]int{}
	if userID <= 0 {
		return out, nil
	}
	rows, err := r.db.Pool.Query(ctx, `
		WITH baseline AS (
			SELECT u.created_at AS reg_at,
			       COALESCE((SELECT marked_all_read_at FROM forum_user_watermarks WHERE user_id = $1 AND forum_id = 0), u.created_at) AS global_wm
			FROM users u
			WHERE u.id = $1
		)
		SELECT t.forum_id, COUNT(*)
		FROM forum_topics t
		CROSS JOIN baseline b
		LEFT JOIN forum_user_watermarks fw ON fw.user_id = $1 AND fw.forum_id = t.forum_id
		LEFT JOIN forum_topic_reads rd ON rd.user_id = $1 AND rd.topic_id = t.id
		WHERE (
			COALESCE(rd.force_unread, FALSE) = TRUE
			OR EXISTS (
				SELECT 1 FROM forum_posts p
				WHERE p.topic_id = t.id
				  AND p.author_id <> $1
				  AND p.id > COALESCE(rd.last_read_post_id, 0)
				  AND p.created_at > GREATEST(b.reg_at, b.global_wm, COALESCE(fw.marked_all_read_at, b.reg_at))
			)
		)
		GROUP BY t.forum_id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var fid int64
		var cnt int
		if err := rows.Scan(&fid, &cnt); err != nil {
			return nil, err
		}
		out[fid] = cnt
	}
	return out, rows.Err()
}

// TopicUnreadStatesForUser повертає кількість непрочитаних постів і ID першого непрочитаного поста для списку тем одним запитом.
func (r *ForumRepo) TopicUnreadStatesForUser(ctx context.Context, userID int64, topicIDs []int64) (map[int64]TopicUnreadState, error) {
	out := map[int64]TopicUnreadState{}
	if userID <= 0 || len(topicIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Pool.Query(ctx, `
		WITH baseline AS (
			SELECT u.created_at AS reg_at,
			       COALESCE((SELECT marked_all_read_at FROM forum_user_watermarks WHERE user_id = $1 AND forum_id = 0), u.created_at) AS global_wm
			FROM users u
			WHERE u.id = $1
		)
		SELECT t.id,
		       COALESCE(rd.force_unread, FALSE) AS forced,
		       COUNT(p.id) FILTER (
		           WHERE p.author_id <> $1
		             AND p.id > COALESCE(rd.last_read_post_id, 0)
		             AND p.created_at > GREATEST(b.reg_at, b.global_wm, COALESCE(fw.marked_all_read_at, b.reg_at))
		       ) AS unread_cnt,
		       COALESCE(MIN(p.id) FILTER (
		           WHERE p.author_id <> $1
		             AND p.id > COALESCE(rd.last_read_post_id, 0)
		             AND p.created_at > GREATEST(b.reg_at, b.global_wm, COALESCE(fw.marked_all_read_at, b.reg_at))
		       ), 0) AS first_unread_id,
		       COALESCE(t.last_post_id, 0) AS last_post_id
		FROM forum_topics t
		CROSS JOIN baseline b
		LEFT JOIN forum_user_watermarks fw ON fw.user_id = $1 AND fw.forum_id = t.forum_id
		LEFT JOIN forum_topic_reads rd ON rd.user_id = $1 AND rd.topic_id = t.id
		LEFT JOIN forum_posts p ON p.topic_id = t.id
		WHERE t.id = ANY($2)
		GROUP BY t.id, rd.force_unread, t.last_post_id
	`, userID, topicIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tid, firstID, lastID int64
		var forced bool
		var cnt int
		if err := rows.Scan(&tid, &forced, &cnt, &firstID, &lastID); err != nil {
			return nil, err
		}
		if forced && cnt == 0 {
			cnt = 1
			if firstID == 0 {
				firstID = lastID
			}
		}
		if cnt > 0 {
			out[tid] = TopicUnreadState{UnreadCount: cnt, FirstUnreadPostID: firstID}
		}
	}
	return out, rows.Err()
}

func (r *ForumRepo) MarkTopicRead(ctx context.Context, userID, topicID, lastPostID int64) error {
	if userID <= 0 || topicID <= 0 {
		return nil
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO forum_topic_reads (user_id, topic_id, last_read_post_id, last_read_at, force_unread)
		VALUES ($1, $2, $3, NOW(), FALSE)
		ON CONFLICT (user_id, topic_id) DO UPDATE
		SET last_read_post_id = GREATEST(forum_topic_reads.last_read_post_id, EXCLUDED.last_read_post_id),
		    last_read_at = NOW(),
		    force_unread = FALSE
	`, userID, topicID, lastPostID)
	return err
}

func (r *ForumRepo) MarkTopicUnread(ctx context.Context, userID, topicID int64) error {
	if userID <= 0 || topicID <= 0 {
		return nil
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO forum_topic_reads (user_id, topic_id, last_read_post_id, last_read_at, force_unread)
		VALUES ($1, $2, 0, NOW(), TRUE)
		ON CONFLICT (user_id, topic_id) DO UPDATE
		SET force_unread = TRUE
	`, userID, topicID)
	return err
}

func (r *ForumRepo) MarkForumAllRead(ctx context.Context, userID, forumID int64) error {
	if userID <= 0 {
		return nil
	}
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO forum_user_watermarks (user_id, forum_id, marked_all_read_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id, forum_id) DO UPDATE SET marked_all_read_at = NOW()
	`, userID, forumID); err != nil {
		return err
	}
	if forumID == 0 {
		_, err = tx.Exec(ctx, `UPDATE forum_topic_reads SET force_unread = FALSE WHERE user_id = $1`, userID)
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE forum_topic_reads rd
			SET force_unread = FALSE
			FROM forum_topics t
			WHERE rd.topic_id = t.id AND rd.user_id = $1 AND t.forum_id = $2
		`, userID, forumID)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ForumRepo) TotalUnreadTopicsForUser(ctx context.Context, userID int64, includeGuides bool) (int, error) {
	if userID <= 0 {
		return 0, nil
	}
	counts, err := r.ForumUnreadCountsForUser(ctx, userID)
	if err != nil {
		return 0, err
	}
	if len(counts) == 0 {
		return 0, nil
	}
	forums, err := r.List(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, f := range forums {
		if f.Audience == "guides" && !includeGuides {
			continue
		}
		total += counts[f.ID]
	}
	return total, nil
}
