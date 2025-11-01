package websocket

import (
	"fmt"
	"net/http"
	"rfx/database"
	"rfx/log"
	"rfx/models"
	"rfx/notification/email"
	"time"

	"github.com/gorilla/websocket"
	cmap "github.com/orcaman/concurrent-map/v2"
)

// The message types are defined in RFC 6455, section 11.8.
const (
	// TextMessage denotes a text data message. The text message payload is
	// interpreted as UTF-8 encoded text data.
	TextMessage = 1
)

type Websocket struct {
	Clients cmap.ConcurrentMap[string, *models.Client]
	// join is a channel for admin online.
	Join chan *models.Client
	// leave is a channel for clients going ofline.
	Leave         chan *models.Client
	TxCh          chan *models.Transaction
	databaseIf    database.Interface
	Email         email.Interface
	serviceLogger log.SLoger
}

func InitWebsocket(databaseIf database.Interface, Email email.Interface, serviceLogger log.SLoger) *Websocket {
	return &Websocket{
		Clients:       cmap.New[*models.Client](),
		Join:          make(chan *models.Client),
		Leave:         make(chan *models.Client),
		TxCh:          make(chan *models.Transaction),
		databaseIf:    databaseIf,
		Email:         Email,
		serviceLogger: serviceLogger,
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func (ws *Websocket) Daemon() {
	//~keeps logging the number of connected users
	go func() {
		// Create a new ticker that ticks every 30 seconds
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop() // Ensure the ticker is stopped when no longer needed

		for range ticker.C {
			ws.serviceLogger.Log.Infoln("Clients connected: ", ws.Clients.Count())
		}
	}()

	go func() {
		for {
			client := <-ws.Join
			go func(client *models.Client) {
				// Add client to local map
				ws.Clients.Set(client.ID, client)
			}(client)
		}
	}()

	go func() {
		for {
			client := <-ws.Leave
			go func(client *models.Client) {
				// Remove client from local map.
				ws.Clients.Remove(client.ID)
			}(client)
		}
	}()

	go func() {
		for {
			tx := <-ws.TxCh
			go func(tx *models.Transaction) {
				// TODO: transmit the transaction to all connected admins.
				keys := ws.Clients.Keys()

				for _, key := range keys {

					client, ok := ws.Clients.Get(key)
					fmt.Println("Emitting to :", client)
					if ok {
						client.SendCh <- &models.Outgoing{
							OutPayload: models.Payload{
								Tag: "new_tx",
								Data: models.Data{
									Transaction: *tx,
								},
							},
						}
					}
				}
			}(tx)
		}
	}()
}
