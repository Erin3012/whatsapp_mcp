package main

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

// Store guarda el historial de mensajes y las sesiones de Claude por chat.
type Store struct{ db *sql.DB }

type Message struct {
	ID        string    `json:"id"`
	Chat      string    `json:"chat"`
	Sender    string    `json:"sender"`
	Text      string    `json:"text"`
	FromMe    bool      `json:"from_me"`
	Timestamp time.Time `json:"timestamp"`
}

type Chat struct {
	JID         string    `json:"jid"`
	LastMessage time.Time `json:"last_message"`
	Preview     string    `json:"preview"`
}

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS messages (
  id TEXT, chat TEXT, sender TEXT, text TEXT, from_me INTEGER, ts INTEGER,
  PRIMARY KEY (id, chat)
);
CREATE INDEX IF NOT EXISTS messages_chat_ts ON messages(chat, ts);
CREATE TABLE IF NOT EXISTS sessions (chat TEXT PRIMARY KEY, session_id TEXT);
`)
	return &Store{db}, err
}

func (s *Store) Save(m Message) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO messages VALUES (?,?,?,?,?,?)`,
		m.ID, m.Chat, m.Sender, m.Text, m.FromMe, m.Timestamp.Unix())
	return err
}

func scanMessages(rows *sql.Rows) ([]Message, error) {
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		var ts int64
		if err := rows.Scan(&m.ID, &m.Chat, &m.Sender, &m.Text, &m.FromMe, &ts); err != nil {
			return nil, err
		}
		m.Timestamp = time.Unix(ts, 0)
		out = append(out, m)
	}
	return out, rows.Err()
}

// Recent devuelve los últimos n mensajes de un chat (más antiguos primero).
func (s *Store) Recent(chat string, n int) ([]Message, error) {
	rows, err := s.db.Query(`SELECT id,chat,sender,text,from_me,ts FROM (
		SELECT * FROM messages WHERE chat=? ORDER BY ts DESC LIMIT ?) ORDER BY ts`, chat, n)
	if err != nil {
		return nil, err
	}
	return scanMessages(rows)
}

func (s *Store) Search(q string, n int) ([]Message, error) {
	rows, err := s.db.Query(`SELECT id,chat,sender,text,from_me,ts FROM messages
		WHERE text LIKE ? ORDER BY ts DESC LIMIT ?`, "%"+q+"%", n)
	if err != nil {
		return nil, err
	}
	return scanMessages(rows)
}

func (s *Store) Chats(n int) ([]Chat, error) {
	rows, err := s.db.Query(`SELECT chat, MAX(ts), text FROM messages GROUP BY chat ORDER BY MAX(ts) DESC LIMIT ?`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Chat
	for rows.Next() {
		var c Chat
		var ts int64
		if err := rows.Scan(&c.JID, &ts, &c.Preview); err != nil {
			return nil, err
		}
		c.LastMessage = time.Unix(ts, 0)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) SessionID(chat string) string {
	var id string
	_ = s.db.QueryRow(`SELECT session_id FROM sessions WHERE chat=?`, chat).Scan(&id)
	return id
}

func (s *Store) SetSessionID(chat, id string) error {
	_, err := s.db.Exec(`INSERT INTO sessions VALUES (?,?) ON CONFLICT(chat) DO UPDATE SET session_id=excluded.session_id`, chat, id)
	return err
}

func (s *Store) ResetSession(chat string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE chat=?`, chat)
	return err
}
