package websocket

import (
	"encoding/json"
	"rfx/models"

	"github.com/gorilla/websocket"
)

func (ws *Websocket) writer(conn *websocket.Conn, OutPayloadCh chan *models.Outgoing, eCh chan error) {
	for payload := range OutPayloadCh {
		byt, err := json.Marshal(payload.OutPayload)
		if err != nil {
			eCh <- err
			return
		}
		err = conn.WriteMessage(TextMessage, byt)
		if err != nil {
			eCh <- err
			return
		}
	}
}
