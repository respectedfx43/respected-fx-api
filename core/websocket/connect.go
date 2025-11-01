package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rfx/models"

	"github.com/gorilla/mux"
)

func (ws *Websocket) Connect(w http.ResponseWriter, r *http.Request) {
	fmt.Println("0")
	vars := mux.Vars(r)
	id := vars["id"]

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		ws.serviceLogger.Log.Errorln(err)
	}

	fmt.Println("1")

	receiveCh := make(chan models.Incomming)
	sendCh := make(chan *models.Outgoing)
	errCh := make(chan error)

	go ws.reader(conn, receiveCh, errCh)
	go ws.writer(conn, sendCh, errCh)

	Client := &models.Client{
		ID:     id,
		Conn:   conn,
		SendCh: sendCh,
	}

	fmt.Println("2")

	ws.Join <- Client
	ws.serviceLogger.Log.Infof("New Admin Connected, ID: %s", id)

	defer func() {
		ws.Leave <- Client
		ws.serviceLogger.Log.Infof("Admin Disconnected, ID: %s", id)
	}()

	ws.delegate(receiveCh, sendCh, errCh)
}

func (ws *Websocket) delegate(receiveCh chan models.Incomming, sendCh chan *models.Outgoing, errCh chan error) {
	for {
		select {
		case i := <-receiveCh:
			var pl models.Payload
			if err := json.Unmarshal(i.InPayload, &pl); err != nil {
				ws.serviceLogger.Log.Errorln(err)
			}
			switch pl.Tag {
			case "get_transactions":
				// go ws.getTransactions(&data.Payload)
			case "filter_transactions":
				// go ws.filterTransactions(&data.Payload)
			default:
				ws.serviceLogger.Log.Errorln("Invalid Tag")
			}
		case err := <-errCh:
			ws.serviceLogger.Log.Errorln("read error: ", err)
			close(errCh)
			close(sendCh)
			close(receiveCh)
			return
		}
	}
}
