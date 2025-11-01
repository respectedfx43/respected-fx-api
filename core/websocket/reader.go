package websocket

import (
	"rfx/models"

	"github.com/gorilla/websocket"
)

func (ws *Websocket) reader(conn *websocket.Conn, incChan chan models.Incomming, eCh chan error) {
	for {
		messageType, inPayload, err := conn.ReadMessage()
		if err != nil {
			eCh <- err
			return
		}
		inc := models.Incomming{
			Mt:        messageType,
			InPayload: inPayload,
		}
		incChan <- inc
	}
}
