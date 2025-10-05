package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

type Handler interface {
	CreateNewSet(w http.ResponseWriter, r *http.Request)
}

type Server struct {
	router   *chi.Mux
	handlers Handler
}

var ws = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WsUserMessageResponse struct {
	Action   string `json:"action"`
	Message  string `json:"message"`
	Username string `json:"username"`
}

func newWsUserMessageResponse(action, message, username string) WsUserMessageResponse {
	return WsUserMessageResponse{
		Action:   action,
		Message:  message,
		Username: username,
	}
}

func (um WsUserMessageResponse) Broadcast() error {
	for client := range clients {
		err := client.WriteJSON(um)
		if err != nil {
			_ = client.Close()
			delete(clients, client)
			return err
		}
	}
	return nil
}

type WsUserListResponse struct {
	Action string   `json:"action"`
	Users  []string `json:"users"`
}

func newWsUserListResponse(action string) WsUserListResponse {
	var users []string
	for _, user := range clients {
		users = append(users, user)
	}
	return WsUserListResponse{
		Action: action,
		Users:  users,
	}
}

func (ul WsUserListResponse) Broadcast() error {
	for client := range clients {
		err := client.WriteJSON(ul)
		if err != nil {
			_ = client.Close()
			delete(clients, client)
			return err
		}
	}
	return nil
}

type WsJsonPayload struct {
	Action   string          `json:"action"`
	Username string          `json:"username"`
	Message  string          `json:"message"`
	WS       *websocket.Conn `json:"-"`
}

var clients = make(map[*websocket.Conn]string)
var wsChan = make(chan WsJsonPayload)

func WsUpgradeHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
	}

	res := newWsUserMessageResponse("on_connect", "Hello From WS Server!", "")

	conn.WriteJSON(res)
	log.Println("Client Connected")

	go ListenWs(conn)
}

func ListenWs(conn *websocket.Conn) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Error : ", r)
		}
		log.Println("Client Disconnected")
		delete(clients, conn)
		res := newWsUserListResponse("list_users")
		res.Broadcast()
		_ = conn.Close()
	}()

	var payload WsJsonPayload
	for {
		err := conn.ReadJSON(&payload)
		if err != nil {
			// do nothing
			// there is no payload currently
			fmt.Println("Error reading payload :", err)
		} else {
			// if payload comes
			fmt.Println("Payload Came : ", payload)
			if payload.Action == "user_joined" {
				clients[conn] = payload.Username
				fmt.Println(clients)
			}
			payload.WS = conn
			wsChan <- payload

		}
	}

}

func ListenToWsChan() {
	for {
		payload := <-wsChan
		switch payload.Action {
		case "user_joined":
			res := newWsUserListResponse("list_users")
			res.Broadcast()
		case "user_message":
			// handle in the next step
			res := newWsUserMessageResponse("message", payload.Message, payload.Username)
			res.Broadcast()
		default:
			log.Println("Invalid action")
		}
	}
}

func NewServer(h Handler) *Server {
	return &Server{
		router:   chi.NewRouter(),
		handlers: h,
	}
}

func (s *Server) registerRoutes() {
	s.router.Route("/", func(r chi.Router) {
		r.Get("/sets", s.handlers.CreateNewSet)
		r.Get("/ws", WsUpgradeHandler)
	})
}

func (s *Server) Start(addr string) {
	go ListenToWsChan()
	s.registerRoutes()
	if addr == "" {
		addr = "8888"
	}
	fmt.Printf("Server is starting at %v \n", addr)
	err := http.ListenAndServe(":"+addr, s.router)
	if err != nil {
		log.Fatal("ListenAndServe error: ", err)
	}
}
