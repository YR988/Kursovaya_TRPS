package main

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"golang.org/x/crypto/bcrypt"

	"net/http"
	"strings"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct {
	ctx   context.Context
	store *PostgresStore
}

func NewApp() *App {
	log.Println("🔍 Проверка подключения к БД...")
	
	store, err := NewPostgresStore()
	if err != nil {
		log.Printf("❌ ФАТАЛЬНАЯ ОШИБКА подключения к БД: %v", err)
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("✅ Подключение к БД успешно")

	if err := store.Init(); err != nil {
		log.Printf("❌ ФАТАЛЬНАЯ ОШИБКА инициализации БД: %v", err)
		log.Fatal("Failed to initialize database:", err)
	}

	log.Println("✅ Инициализация БД успешна")
	return &App{store: store}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	log.Println("🚀 Application started!")
}

// Авторизация
func (a *App) Login(username string, password string) string {
	log.Printf("🔄 Попытка входа: %s", username)
	
	user, err := a.store.GetUserByUsername(username)
	if err != nil {
		log.Printf("❌ Пользователь не найден: %s", username)
		return errorResponse("Пользователь не найден")
	}

	if !checkPasswordHash(password, user.PasswordHash) {
		log.Printf("❌ Неверный пароль для пользователя: %s", username)
		return errorResponse("Неверный пароль")
	}

	// Обновляем статус онлайн
	a.store.UpdateUserOnlineStatus(user.ID, true)

	log.Printf("✅ Успешный вход: %s (ID: %d)", username, user.ID)

	return successResponse(map[string]interface{}{
		"user": map[string]interface{}{
			"id":       strconv.Itoa(user.ID),
			"username": user.Username,
			"email":    user.Email,
			"online":   true,
		},
	})
}

// Регистрация
func (a *App) Register(username string, email string, password string) string {
	log.Printf("🔄 Попытка регистрации: %s (%s)", username, email)
	
	user, err := a.store.CreateUser(username, email, password)
	if err != nil {
		log.Printf("❌ Ошибка регистрации: %v", err)
		return errorResponse("Пользователь с таким именем или email уже существует")
	}

	log.Printf("✅ Успешная регистрация: %s (ID: %d)", username, user.ID)

	return successResponse(map[string]interface{}{
		"user": map[string]interface{}{
			"id":       strconv.Itoa(user.ID),
			"username": user.Username,
			"email":    user.Email,
			"online":   true,
		},
	})
}

// Получение списка чатов пользователя
func (a *App) GetUserChats(userID interface{}) string {
	log.Printf("🔄 Получение чатов для пользователя: %v (тип: %T)", userID, userID)
	
	var userIDInt int
	
	switch v := userID.(type) {
	case float64:
		userIDInt = int(v)
	case int:
		userIDInt = v
	case string:
		var err error
		userIDInt, err = strconv.Atoi(v)
		if err != nil {
			log.Printf("❌ Неверный ID пользователя: %s", v)
			return "[]"
		}
	default:
		log.Printf("❌ Неизвестный тип ID пользователя: %T %v", userID, userID)
		return "[]"
	}

	chats, err := a.store.GetUserChats(userIDInt)
	if err != nil {
		log.Printf("❌ Ошибка получения чатов: %v", err)
		return "[]"
	}

	log.Printf("✅ Найдено чатов: %d", len(chats))
	
	data, _ := json.Marshal(chats)
	return string(data)
}

// Создание чата
func (a *App) CreateChat(name string, chatType string, memberIDs []interface{}, creatorID string) string {
	log.Printf("🔄 Создание чата: name=%s, type=%s, members=%v, creator=%s", 
		name, chatType, memberIDs, creatorID)
	
	// Преобразуем creatorID из string в int
	creatorIDInt, err := strconv.Atoi(creatorID)
	if err != nil {
		log.Printf("❌ Ошибка преобразования creatorID: %v", err)
		return errorResponse("Неверный ID пользователя")
	}

	// Преобразуем memberIDs из []interface{} в []int
	var memberIDsInt []int
	for _, id := range memberIDs {
		switch v := id.(type) {
		case float64: // JavaScript числа приходят как float64
			memberIDsInt = append(memberIDsInt, int(v))
		case int:
			memberIDsInt = append(memberIDsInt, v)
		case string:
			idInt, err := strconv.Atoi(v)
			if err != nil {
				log.Printf("❌ Ошибка преобразования memberID %s: %v", v, err)
				continue
			}
			memberIDsInt = append(memberIDsInt, idInt)
		default:
			log.Printf("❌ Неизвестный тип memberID: %T %v", id, id)
		}
	}
	
	log.Printf("🔧 Преобразованные IDs: creator=%d, members=%v", creatorIDInt, memberIDsInt)

	// Вызываем метод хранилища
	chat, err := a.store.CreateChat(name, chatType, memberIDsInt, creatorIDInt)
	if err != nil {
		log.Printf("❌ Ошибка создания чата в БД: %v", err)
		return errorResponse("Ошибка создания чата: " + err.Error())
	}
	
	log.Printf("✅ Чат успешно создан: %+v", chat)
	return successResponse(map[string]interface{}{
		"chat": chat,
	})
}

// Отправка сообщения (обновлено для поддержки файлов)
func (a *App) SendMessage(chatID interface{}, authorID interface{}, content string, fileData map[string]interface{}) string {
	log.Printf("🔄 Отправка сообщения: chat=%v, author=%v, content=%s, file=%v", 
		chatID, authorID, content, fileData != nil)
	
	// Проверка на пустое сообщение и отсутствие файла
	if content == "" && fileData == nil {
		log.Printf("❌ Пустое сообщение и нет файла")
		return errorResponse("Сообщение не может быть пустым")
	}

	// Преобразуем chatID
	var chatIDInt int
	switch v := chatID.(type) {
	case float64:
		chatIDInt = int(v)
	case int:
		chatIDInt = v
	case string:
		var err error
		chatIDInt, err = strconv.Atoi(v)
		if err != nil {
			log.Printf("❌ Неверный ID чата: %s", v)
			return errorResponse("Неверный ID чата")
		}
	default:
		log.Printf("❌ Неизвестный тип ID чата: %T %v", chatID, chatID)
		return errorResponse("Неверный ID чата")
	}

	var authorIDInt int
	switch v := authorID.(type) {
	case float64:
		authorIDInt = int(v)
	case int:
		authorIDInt = v
	case string:
		var err error
		authorIDInt, err = strconv.Atoi(v)
		if err != nil {
			log.Printf("❌ Неверный ID автора: %s", v)
			return errorResponse("Неверный ID автора")
		}
	default:
		log.Printf("❌ Неизвестный тип ID автора: %T %v", authorID, authorID)
		return errorResponse("Неверный ID автора")
	}

	log.Printf("🔧 Преобразованные IDs: chat=%d, author=%d", chatIDInt, authorIDInt)

	// Обрабатываем файл если есть
	var fileInfo *FileData
	if fileData != nil {
		fileName, _ := fileData["fileName"].(string)
		fileSize, _ := fileData["fileSize"].(float64)
		fileType, _ := fileData["fileType"].(string)
		fileContent, _ := fileData["fileContent"].(string)

		if fileName != "" {
			// Сохраняем файл на диск
			filePath, err := a.saveFile(fileName, fileContent)
			if err != nil {
				log.Printf("❌ Ошибка сохранения файла: %v", err)
				return errorResponse("Ошибка сохранения файла: " + err.Error())
			}

			fileInfo = &FileData{
				FileName: fileName,
				FileSize: int64(fileSize),
				FileType: fileType,
				FileURL:  filePath,
			}
			log.Printf("✅ Файл сохранен: %s", fileName)
		}
	}

	message, err := a.store.CreateMessage(chatIDInt, authorIDInt, content, fileInfo)
	if err != nil {
		log.Printf("❌ Ошибка отправки сообщения: %v", err)
		return errorResponse("Ошибка отправки сообщения: " + err.Error())
	}

	log.Printf("✅ Сообщение отправлено: ID=%d, chat=%d, author=%d, type=%s", 
		message["id"], chatIDInt, authorIDInt, message["type"])
	return successResponse(map[string]interface{}{
		"message": message,
	})
}

// Сохранение файла на диск
func (a *App) saveFile(fileName string, fileContent string) (string, error) {
	filesDir := "files"
	if _, err := os.Stat(filesDir); os.IsNotExist(err) {
		err := os.Mkdir(filesDir, 0755)
		if err != nil {
			return "", fmt.Errorf("не удалось создать папку для файлов: %v", err)
		}
	}

	// Создаем уникальное имя файла
	ext := filepath.Ext(fileName)
	name := fileName[:len(fileName)-len(ext)]
	timestamp := strconv.FormatInt(time.Now().UnixNano(), 10)
	uniqueFileName := name + "_" + timestamp + ext
	filePath := filepath.Join(filesDir, uniqueFileName)

	decoded, err := base64.StdEncoding.DecodeString(fileContent)
	if err != nil {
		return "", fmt.Errorf("ошибка декодирования файла: %v", err)
	}

	err = os.WriteFile(filePath, decoded, 0644)
	if err != nil {
		return "", fmt.Errorf("ошибка сохранения файла: %v", err)
	}

	return filePath, nil
}

func (a *App) GetChatMessages(chatID interface{}) string {
	log.Printf("🔄 Получение сообщений чата: %v (тип: %T)", chatID, chatID)
	
	var chatIDInt int
	
	switch v := chatID.(type) {
	case float64: 
		chatIDInt = int(v)
	case int:
		chatIDInt = v
	case string:
		var err error
		chatIDInt, err = strconv.Atoi(v)
		if err != nil {
			log.Printf("❌ Неверный ID чата: %s", v)
			return "[]"
		}
	default:
		log.Printf("❌ Неизвестный тип ID чата: %T %v", chatID, chatID)
		return "[]"
	}

	log.Printf("🔧 Преобразованный ID чата: %d", chatIDInt)

	messages, err := a.store.GetChatMessages(chatIDInt)
	if err != nil {
		log.Printf("❌ Ошибка получения сообщений: %v", err)
		return "[]"
	}

	log.Printf("✅ Найдено сообщений: %d", len(messages))
	
	data, _ := json.Marshal(messages)
	return string(data)
}

func (a *App) GetUsers(excludeUserID interface{}) string {
	log.Printf("🔄 Получение списка пользователей (исключая: %v, тип: %T)", excludeUserID, excludeUserID)
	
	var excludeID int
	
	switch v := excludeUserID.(type) {
	case float64:
		excludeID = int(v)
	case int:
		excludeID = v
	case string:
		var err error
		excludeID, err = strconv.Atoi(v)
		if err != nil {
			log.Printf("❌ Неверный ID пользователя для исключения: %s", v)
			return "[]"
		}
	default:
		log.Printf("❌ Неизвестный тип ID для исключения: %T %v", excludeUserID, excludeUserID)
		return "[]"
	}

	users, err := a.store.GetUsers(excludeID)
	if err != nil {
		log.Printf("❌ Ошибка получения пользователей: %v", err)
		return "[]"
	}

	log.Printf("✅ Найдено пользователей: %d", len(users))
	
	data, _ := json.Marshal(users)
	return string(data)
}

// Поиск пользователей
func (a *App) SearchUsers(query string, excludeUserID interface{}) string {
	log.Printf("🔄 Поиск пользователей: query=%s, exclude=%v", query, excludeUserID)
	
	if len(query) < 2 {
		return "[]" 
	}
	
	excludeID := convertToInt(excludeUserID)
	
	users, err := a.store.SearchUsers(query, excludeID)
	if err != nil {
		log.Printf("❌ Ошибка поиска пользователей: %v", err)
		return "[]"
	}

	log.Printf("✅ Найдено пользователей: %d", len(users))
	
	data, _ := json.Marshal(users)
	return string(data)
}

func (a *App) DeleteMessage(messageID interface{}, userID interface{}) string {
	log.Printf("🔄 Удаление сообщения: message=%v, user=%v", messageID, userID)
	
	messageIDInt := convertToInt(messageID)
	userIDInt := convertToInt(userID)
	
	if messageIDInt == 0 || userIDInt == 0 {
		return errorResponse("Неверные параметры")
	}

	err := a.store.DeleteMessage(messageIDInt, userIDInt)
	if err != nil {
		log.Printf("❌ Ошибка удаления сообщения: %v", err)
		return errorResponse("Ошибка удаления: " + err.Error())
	}

	log.Printf("✅ Сообщение удалено: %d", messageIDInt)
	return successResponse(map[string]interface{}{
		"message": "Сообщение удалено",
	})
}

// Удаление чата
func (a *App) DeleteChat(chatID interface{}, userID interface{}) string {
	log.Printf("🔄 Удаление чата: chat=%v, user=%v", chatID, userID)
	
	chatIDInt := convertToInt(chatID)
	userIDInt := convertToInt(userID)
	
	if chatIDInt == 0 || userIDInt == 0 {
		return errorResponse("Неверные параметры")
	}

	err := a.store.DeleteChat(chatIDInt, userIDInt)
	if err != nil {
		log.Printf("❌ Ошибка удаления чата: %v", err)
		return errorResponse("Ошибка удаления: " + err.Error())
	}

	log.Printf("✅ Чат удален: %d", chatIDInt)
	return successResponse(map[string]interface{}{
		"message": "Чат удален",
	})
}

func (a *App) GetChatInfo(chatID interface{}) string {
    log.Printf("🔄 Получение информации о чате: %v", chatID)
    
    chatIDInt := convertToInt(chatID)
    if chatIDInt == 0 {
        return "{}"
    }

    // Получаем базовую информацию о чате через store
    chat, err := a.store.getChatByID(chatIDInt)
    if err != nil {
        log.Printf("❌ Ошибка получения информации о чате: %v", err)
        return "{}"
    }

    // Получаем участников
    members, err := a.store.GetChatMembersDetailed(chatIDInt)
    if err != nil {
        log.Printf("❌ Ошибка получения участников чата: %v", err)
        members = []User{}
    }

    chatInfo := map[string]interface{}{
        "id":          chatIDInt,
        "name":        chat["name"],
        "type":        chat["type"],
        "createdAt":   chat["createdAt"],
        "members":     members,
        "memberCount": len(members),
    }

    data, _ := json.Marshal(chatInfo)
    return string(data)
}

// Выход из системы
func (a *App) Logout(userID interface{}) {
	log.Printf("🔄 Выход пользователя: %v (тип: %T)", userID, userID)
	
	var userIDInt int
	
	switch v := userID.(type) {
	case float64:
		userIDInt = int(v)
	case int:
		userIDInt = v
	case string:
		var err error
		userIDInt, err = strconv.Atoi(v)
		if err != nil {
			log.Printf("❌ Неверный ID пользователя: %s", v)
			return
		}
	default:
		log.Printf("❌ Неизвестный тип ID пользователя: %T %v", userID, userID)
		return
	}
	
	a.store.UpdateUserOnlineStatus(userIDInt, false)
	log.Printf("✅ Пользователь вышел из системы: %d", userIDInt)
}

func (a *App) GetUserSettings(userID interface{}) string {
    log.Printf("🔄 Получение настроек пользователя: %v", userID)
    
    userIDInt := convertToInt(userID)
    if userIDInt == 0 {
        return errorResponse("Неверный ID пользователя")
    }
    
    settings, err := a.store.GetUserSettings(userIDInt)
    if err != nil {
        log.Printf("❌ Ошибка получения настроек: %v", err)
        return errorResponse("Ошибка получения настроек")
    }
    
    return successResponse(map[string]interface{}{
        "settings": settings,
    })
}

// Обновление настроек
func (a *App) UpdateUserSettings(settingsJSON string) string {
    log.Printf("🔄 Обновление настроек пользователя")
    
    var settings UserSettings
    if err := json.Unmarshal([]byte(settingsJSON), &settings); err != nil {
        log.Printf("❌ Ошибка парсинга настроек: %v", err)
        return errorResponse("Неверный формат настроек")
    }
    
    if err := a.store.UpdateUserSettings(&settings); err != nil {
        log.Printf("❌ Ошибка обновления настроек: %v", err)
        return errorResponse("Ошибка обновления настроек")
    }
    
    log.Printf("✅ Настройки обновлены для пользователя %d", settings.UserID)
    return successResponse(map[string]interface{}{
        "message": "Настройки сохранены",
    })
}

func (a *App) UpdateUsername(userID interface{}, newUsername string) string {
    log.Printf("🔄 Обновление имени пользователя %v на %s", userID, newUsername)
    
    userIDInt := convertToInt(userID)
    if userIDInt == 0 || newUsername == "" {
        return errorResponse("Неверные параметры")
    }
    
    // Проверяем, не занято ли имя
    var exists int
    err := a.store.db.QueryRow(
        "SELECT COUNT(*) FROM users WHERE username = $1 AND id != $2",
        newUsername, userIDInt,
    ).Scan(&exists)
    
    if err != nil {
        log.Printf("❌ Ошибка проверки имени: %v", err)
        return errorResponse("Ошибка проверки имени")
    }
    
    if exists > 0 {
        return errorResponse("Имя пользователя уже занято")
    }
    
    if err := a.store.UpdateUsername(userIDInt, newUsername); err != nil {
        log.Printf("❌ Ошибка обновления имени: %v", err)
        return errorResponse("Ошибка обновления имени")
    }
    
    log.Printf("✅ Имя пользователя обновлено: %s", newUsername)
    return successResponse(map[string]interface{}{
        "message": "Имя пользователя обновлено",
        "username": newUsername,
    })
}

// Смена пароля
func (a *App) ChangePassword(userID interface{}, oldPassword, newPassword string) string {
    log.Printf("🔄 Смена пароля пользователя %v", userID)
    
    userIDInt := convertToInt(userID)
    if userIDInt == 0 || oldPassword == "" || newPassword == "" {
        return errorResponse("Неверные параметры")
    }
    
    if len(newPassword) < 6 {
        return errorResponse("Пароль должен быть не менее 6 символов")
    }
    
    // Получаем текущий хеш пароля
    var currentHash string
    err := a.store.db.QueryRow(
        "SELECT password_hash FROM users WHERE id = $1",
        userIDInt,
    ).Scan(&currentHash)
    
    if err != nil {
        log.Printf("❌ Ошибка получения пароля: %v", err)
        return errorResponse("Ошибка смены пароля")
    }
    
    if !checkPasswordHash(oldPassword, currentHash) {
        return errorResponse("Неверный текущий пароль")
    }
    
    // Хешируем новый пароль
    newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
    if err != nil {
        log.Printf("❌ Ошибка хеширования пароля: %v", err)
        return errorResponse("Ошибка смены пароля")
    }
    
    if err := a.store.ChangePassword(userIDInt, currentHash, string(newHash)); err != nil {
        log.Printf("❌ Ошибка смены пароля: %v", err)
        return errorResponse(err.Error())
    }
    
    log.Printf("✅ Пароль успешно изменен")
    return successResponse(map[string]interface{}{
        "message": "Пароль успешно изменен",
    })
}

func (a *App) DeleteAccount(userID interface{}, password string) string {
    log.Printf("🔄 Удаление аккаунта пользователя %v", userID)
    
    userIDInt := convertToInt(userID)
    if userIDInt == 0 || password == "" {
        return errorResponse("Неверные параметры")
    }
    
    // Получаем текущий хеш пароля
    var currentHash string
    err := a.store.db.QueryRow(
        "SELECT password_hash FROM users WHERE id = $1",
        userIDInt,
    ).Scan(&currentHash)
    
    if err != nil {
        log.Printf("❌ Ошибка получения пароля: %v", err)
        return errorResponse("Ошибка удаления аккаунта")
    }
    
    if !checkPasswordHash(password, currentHash) {
        return errorResponse("Неверный пароль")
    }
    
    if err := a.store.DeleteAccount(userIDInt, currentHash); err != nil {
        log.Printf("❌ Ошибка удаления аккаунта: %v", err)
        return errorResponse(err.Error())
    }
    
    log.Printf("✅ Аккаунт пользователя %d удален", userIDInt)
    return successResponse(map[string]interface{}{
        "message": "Аккаунт успешно удален",
    })
}

func convertToInt(value interface{}) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		result, _ := strconv.Atoi(v)
		return result
	default:
		return 0
	}
}

// Вспомогательные функции
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func successResponse(data map[string]interface{}) string {
	data["success"] = true
	result, _ := json.Marshal(data)
	return string(result)
}

func errorResponse(message string) string {
	result, _ := json.Marshal(map[string]interface{}{
		"success": false,
		"error":   message,
	})
	return string(result)
}

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "Discord Messenger",
		Width:  1400,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: NewFileHandler(), // Добавьте эту строку
		},
		BackgroundColour: &options.RGBA{R: 32, G: 33, B: 36, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

type FileHandler struct {
	http.Handler
}

func NewFileHandler() *FileHandler {
	return &FileHandler{}
}

func (h *FileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Разрешаем доступ к файлам в папке avatars
	if strings.HasPrefix(r.URL.Path, "/avatars/") {
		http.ServeFile(w, r, "."+r.URL.Path)
		return
	}
	
	// Для других запросов возвращаем 404
	http.NotFound(w, r)
}

func (a *App) GetUserSettingsByID(userID interface{}) string {
    log.Printf("🔄 Получение настроек пользователя по ID: %v", userID)
    
    userIDInt := convertToInt(userID)
    if userIDInt == 0 {
        return errorResponse("Неверный ID пользователя")
    }
    
    settings, err := a.store.GetUserSettings(userIDInt)
    if err != nil {
        log.Printf("❌ Ошибка получения настроек: %v", err)
        return errorResponse("Ошибка получения настроек")
    }
    
    return successResponse(map[string]interface{}{
        "settings": settings,
    })
}

func (a *App) GetChatForUser(chatID interface{}, userID interface{}) string {
    log.Printf("🔄 Получение чата для пользователя: chat=%v, user=%v", chatID, userID)
    
    chatIDInt := convertToInt(chatID)
    userIDInt := convertToInt(userID)
    
    if chatIDInt == 0 || userIDInt == 0 {
        return errorResponse("Неверные параметры")
    }

    chat, err := a.store.GetChatForUser(chatIDInt, userIDInt)
    if err != nil {
        log.Printf("❌ Ошибка получения чата: %v", err)
        return errorResponse("Чат не найден")
    }

    // Получаем участников
    members, err := a.store.GetChatMembersDetailed(chatIDInt)
    if err != nil {
        log.Printf("❌ Ошибка получения участников чата: %v", err)
        members = []User{}
    }

    chat["members"] = members
    chat["memberCount"] = len(members)

    return successResponse(map[string]interface{}{
        "chat": chat,
    })
}