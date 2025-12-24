package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	UserID int
	Conn   *websocket.Conn
	Send   chan []byte
}

type WebSocketServer struct {
	Clients    map[int]*Client
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
	store      *PostgresStore
}

func NewWebSocketServer(store *PostgresStore) *WebSocketServer {
	return &WebSocketServer{
		Clients:    make(map[int]*Client),
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		store:      store,
	}
}

func (ws *WebSocketServer) Run() {
	log.Println("WebSocket сервер запущен")
	
	for {
		select {
		case client := <-ws.Register:
			ws.mu.Lock()
			ws.Clients[client.UserID] = client
			ws.mu.Unlock()
			log.Printf("Пользователь %d подключен", client.UserID)
			
			go ws.handleClient(client)

		case client := <-ws.Unregister:
			ws.mu.Lock()
			if _, ok := ws.Clients[client.UserID]; ok {
				delete(ws.Clients, client.UserID)
				close(client.Send)
			}
			ws.mu.Unlock()
			log.Printf("Пользователь %d отключен", client.UserID)

		case message := <-ws.Broadcast:
			ws.broadcastMessage(message)
		}
	}
}

func (ws *WebSocketServer) handleClient(client *Client) {
    client.Conn.SetReadLimit(512 * 1024) // 512KB
    client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
    client.Conn.SetPongHandler(func(string) error {
        client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
        return nil
    })
    
    defer func() {
        ws.Unregister <- client
        client.Conn.Close()
        log.Printf("WebSocket: Пользователь %d отключен", client.UserID)
    }()
    
    go ws.writePump(client)
    
    for {
        _, message, err := client.Conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("WebSocket ошибка для пользователя %d: %v", client.UserID, err)
            } else {
                log.Printf("ℹWebSocket: Пользователь %d отключился", client.UserID)
            }
            break
        }
        
        ws.processMessage(client, message)
    }
}

func (ws *WebSocketServer) processMessage(client *Client, message []byte) {
    var data map[string]interface{}
    if err := json.Unmarshal(message, &data); err != nil {
        log.Printf("Ошибка парсинга сообщения: %v", err)
        return
    }

    msgType, _ := data["type"].(string)
    log.Printf("Тип сообщения от пользователя %d: %s", client.UserID, msgType)

    switch msgType {
    case "ping":
        response := map[string]interface{}{
            "type":      "pong",
            "timestamp": time.Now().Unix(),
        }
        jsonData, _ := json.Marshal(response)
        client.Send <- jsonData

    case "subscribe_to_chat":
        chatID, ok := data["chatId"].(float64)
        if !ok {
            log.Println("Некорректный chatId в subscribe_to_chat")
            return
        }
        log.Printf("Пользователь %d подписался на чат %d", client.UserID, int(chatID))

    case "user_typing":
        chatID, ok := data["chatId"].(float64)
        if !ok { return }
        typing, _ := data["typing"].(bool)
        event := map[string]interface{}{
            "type":    "user_typing",
            "chatId":  int(chatID),
            "userId":  client.UserID,
            "typing":  typing,
        }
        ws.SendToChat(int(chatID), mustJSON(event))

    case "read_receipt":
        chatID, _ := data["chatId"].(float64)
        log.Printf("Пользователь %d прочитал сообщение в чате %d", client.UserID, int(chatID))
    }
}

func mustJSON(v interface{}) []byte {
    b, _ := json.Marshal(v)
    return b
}

func (ws *WebSocketServer) broadcastMessage(message []byte) {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	for _, client := range ws.Clients {
		select {
		case client.Send <- message:
		default:
			close(client.Send)
			delete(ws.Clients, client.UserID)
		}
	}
}

func (ws *WebSocketServer) SendToUser(userID int, message []byte) {
	ws.mu.RLock()
	client, ok := ws.Clients[userID]
	ws.mu.RUnlock()

	if ok {
		select {
		case client.Send <- message:
		default:
			log.Printf("Не удалось отправить сообщение пользователю %d", userID)
		}
	}
}

func (ws *WebSocketServer) SendToChat(chatID int, message []byte) error {
    members, err := ws.store.GetChatMembersDetailed(chatID)
    if err != nil {
        log.Printf("WebSocket: Ошибка получения участников чата %d: %v", chatID, err)
        return err
    }
    
    log.Printf("WebSocket: Участников чата %d: %d", chatID, len(members))
    
    ws.mu.RLock()
    defer ws.mu.RUnlock()
    
    sentCount := 0
    for _, member := range members {
        if client, ok := ws.Clients[member.ID]; ok {
            select {
            case client.Send <- message:
                sentCount++
                log.Printf("Отправлено пользователю %d (%s)", member.ID, member.Username)
            default:
                log.Printf("Переполнен буфер пользователя %d", member.ID)
            }
        } else {
            log.Printf("Пользователь %d не подключен", member.ID)
        }
    }
    
    log.Printf("WebSocket: Сообщение отправлено %d/%d участникам", sentCount, len(members))
    return nil
}

func (ws *WebSocketServer) writePump(client *Client) {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func SendNewMessageEvent(ws *WebSocketServer, chatID int, message map[string]interface{}) {
    event := map[string]interface{}{
        "type":    "new_message",  
        "chatId":  chatID,         
        "message": message,    
    }
    
    jsonData, err := json.Marshal(event)
    if err != nil {
        log.Printf("Ошибка маршалинга сообщения: %v", err)
        return
    }
    
    log.Printf("WebSocket: Отправка нового сообщения в чат %d", chatID)
    
    ws.mu.RLock()
    log.Printf("WebSocket: Активные подключения: %d", len(ws.Clients))
    for userID, client := range ws.Clients {
        log.Printf("Пользователь %d: канал размером %d", userID, len(client.Send))
    }
    ws.mu.RUnlock()
    
    if err := ws.SendToChat(chatID, jsonData); err != nil {
        log.Printf("WebSocket: Ошибка отправки в чат %d: %v", chatID, err)
        
        ws.Broadcast <- jsonData
    }
}

func SendUserOnlineEvent(ws *WebSocketServer, userID int) {
	event := map[string]interface{}{
		"type": "user_online",
		"data": map[string]interface{}{
			"userId": userID,
		},
	}

	jsonData, err := json.Marshal(event)
	if err != nil {
		log.Printf("Ошибка маршалинга: %v", err)
		return
	}

	ws.Broadcast <- jsonData
}

func SendUserOfflineEvent(ws *WebSocketServer, userID int) {
	event := map[string]interface{}{
		"type": "user_offline",
		"data": map[string]interface{}{
			"userId": userID,
		},
	}

	jsonData, err := json.Marshal(event)
	if err != nil {
		log.Printf("Ошибка маршалинга: %v", err)
		return
	}

	ws.Broadcast <- jsonData
}

func (a *App) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		http.Error(w, "user_id required", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Ошибка WebSocket: %v", err)
		return
	}

	client := &Client{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	a.wsServer.Register <- client
	go a.wsServer.writePump(client)
	go a.wsServer.handleClient(client)
}

func SendChatUpdatedEvent(ws *WebSocketServer, chatID int, updates map[string]interface{}) {
	event := map[string]interface{}{
		"type": "chat_updated",
		"data": map[string]interface{}{
			"chatId":  chatID,
			"updates": updates,
		},
	}

	jsonData, err := json.Marshal(event)
	if err != nil {
		log.Printf("Ошибка маршалинга: %v", err)
		return
	}

	ws.SendToChat(chatID, jsonData)
}