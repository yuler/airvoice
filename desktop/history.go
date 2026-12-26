package main

import "github.com/yuler/airvoice/cli/history"

type HistoryEntry = history.Entry
type HistoryStore = history.Store

func NewHistoryStore(dbPath string) (*HistoryStore, error) {
	return history.Open(dbPath)
}
