package models

import "github.com/gorilla/websocket"

type Incomming struct {
	Mt        int
	InPayload []byte
}

type Client struct {
	ID     string
	Conn   *websocket.Conn
	SendCh chan *Outgoing
}

type Outgoing struct {
	Mt         int
	OutPayload Payload `json:"out_payload"`
}

type Payload struct {
	Status     string `json:"status"`
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Tag        string `json:"tag"`
	Data       Data   `json:"data"`
}

type Data struct {
	Transaction Transaction `json:"transaction"`
}
