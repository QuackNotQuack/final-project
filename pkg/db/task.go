package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Task represents a row in scheduler table
type Task struct {
	ID      int64  `json:"id,omitempty"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask inserts a task into the scheduler table and returns its id
func AddTask(t *Task) (int64, error) {
	const q = `
		INSERT INTO scheduler (date, title, comment, repeat)
		VALUES (?, ?, ?, ?)
	`
	res, err := DB.Exec(q, t.Date, t.Title, t.Comment, t.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetDB returns the underlying *sql.DB if needed elsewhere
func GetDB() *sql.DB {
	return DB
}

// Tasks returns tasks ordered by date with optional search
func Tasks(limit int, search string) ([]*Task, error) {
	if limit <= 0 {
		limit = 50
	}
	search = strings.TrimSpace(search)

	var (
		rows *sql.Rows
		err  error
	)

	switch {
	case search == "":
		rows, err = DB.Query(
			`SELECT id, date, title, comment, repeat
			 FROM scheduler
			 ORDER BY date
			 LIMIT ?`, limit)

	case isSearchDate(search): // dd.mm.yyyy is the exact date
		date := toDateFmt(search)
		rows, err = DB.Query(
			`SELECT id, date, title, comment, repeat
			 FROM scheduler
			 WHERE date = ?
			 ORDER BY date
			 LIMIT ?`, date, limit)

	default: // LIKE in title/comment
		like := "%" + search + "%"
		rows, err = DB.Query(
			`SELECT id, date, title, comment, repeat
			 FROM scheduler
			 WHERE title LIKE ? OR comment LIKE ?
			 ORDER BY date
			 LIMIT ?`, like, like, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Always return [] rather than nil
	out := make([]*Task, 0, limit)

	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// isSearchDate checks for dd.mm.yyyy format
func isSearchDate(s string) bool {
	return len(s) == 10 && s[2] == '.' && s[5] == '.'
}

// toDateFmt converts dd.mm.yyyy to the correct form
func toDateFmt(s string) string {
	return s[6:10] + s[3:5] + s[0:2]
}

// GetTask returns a task by id.
func GetTask(id int64) (*Task, error) {
	const q = `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	var t Task
	err := DB.QueryRow(q, id).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("task not found")
		}
		return nil, err
	}
	return &t, nil
}

// UpdateTask updates an existing task by id.
func UpdateTask(t *Task) error {
	const q = `
		UPDATE scheduler
		   SET date = ?, title = ?, comment = ?, repeat = ?
		 WHERE id = ?
	`
	res, err := DB.Exec(q, t.Date, t.Title, t.Comment, t.Repeat, t.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("incorrect id for updating task")
	}
	return nil
}

func DeleteTask(id int64) error {
	const q = `DELETE FROM scheduler WHERE id = ?`
	res, err := DB.Exec(q, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("task not found")
	}
	return nil
}

func UpdateDate(next string, id int64) error {
	const q = `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := DB.Exec(q, next, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("task not found")
	}
	return nil
}
