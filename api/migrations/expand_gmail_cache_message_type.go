package migrations

import "database/sql"

type expandGmailCacheMessageType struct{}

func (*expandGmailCacheMessageType) Name() string   { return "expand_gmail_cache_message_type" }
func (*expandGmailCacheMessageType) SkipProd() bool { return false }

func (*expandGmailCacheMessageType) Up(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE processed_gmail_messages
		ALTER COLUMN message_type TYPE VARCHAR(255)
	`)
	return err
}

func (*expandGmailCacheMessageType) Down(tx *sql.Tx) error {
	_, err := tx.Exec(`
		ALTER TABLE processed_gmail_messages
		ALTER COLUMN message_type TYPE VARCHAR(50)
	`)
	return err
}
