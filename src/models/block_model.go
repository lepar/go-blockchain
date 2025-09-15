package models

// Models package for block related data

type Header struct {
	BlockNumber int    `json:"number"`
	PrevHash    string `json:"prev_hash"`
	Hash        string `json:"hash"`
	Timestamp   string `json:"timestamp"`
}

type Body struct {
	Transactions []Transaction `json:"transactions"`
}

type Block struct {
	Header Header
	Body   Body
}

type Transaction struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Value int64  `json:"value"`
	Data  string `json:"data"`
	Hash  string `json:"hash"`
}
