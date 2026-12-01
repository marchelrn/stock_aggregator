package migrations

import (
	"database/sql"
	"log"
)

type AlterTablesAddBrokerHiddenFromAllocationCard struct{}

func getAlterTablesAddBrokerHiddenFromAllocationCard() migration {
	return &AlterTablesAddBrokerHiddenFromAllocationCard{}
}

func (m *AlterTablesAddBrokerHiddenFromAllocationCard) Name() string {
	return "alter_tables_add_broker_hidden_from_allocation_card"
}

func (m *AlterTablesAddBrokerHiddenFromAllocationCard) SkipProd() bool {
	return false
}

func (m *AlterTablesAddBrokerHiddenFromAllocationCard) Up(conn *sql.Tx) error {
	log.Println("Running migration: alter_tables_add_broker_hidden_from_allocation_card")

	// add hidden_from_allocation_card column to brokers table
	_, err := conn.Exec(`
		ALTER TABLE brokers
		ADD COLUMN IF NOT EXISTS hidden_from_allocation_card BOOLEAN NOT NULL DEFAULT FALSE;

	`)
	if err != nil {
		return err
	}

	return nil
}

func (m *AlterTablesAddBrokerHiddenFromAllocationCard) Down(conn *sql.Tx) error {
	_, err := conn.Exec("ALTER TABLE brokers DROP COLUMN IF EXISTS hidden_from_allocation_card")
	return err
}
