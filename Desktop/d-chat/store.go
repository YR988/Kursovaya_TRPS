package main

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore() (*PostgresStore, error) {
	connStr := "host=localhost port=9876 user=postgres password=098642321 dbname=messenger sslmode=disable"
	
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("cannot open db: %v", err)
	}
	
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("cannot connect to db: %v", err)
	}
	
	log.Println("✅ Connected to PostgreSQL!")
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Init() error {
	err := s.createTables()
	if err != nil {
		return err
	}
	
	return s.createDemoUser()
}

// В методе createTables исправим ограничение CHECK
func (s *PostgresStore) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username VARCHAR(50) UNIQUE NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			online BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS chats (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			type VARCHAR(20) NOT NULL CHECK (type IN ('direct', 'group')),
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS chat_members (
			chat_id INTEGER REFERENCES chats(id) ON DELETE CASCADE,
			user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
			joined_at TIMESTAMPTZ DEFAULT NOW(),
			PRIMARY KEY (chat_id, user_id)
		)`,

		// Исправляем ограничение CHECK для типа сообщения
		`CREATE TABLE IF NOT EXISTS messages (
			id SERIAL PRIMARY KEY,
			chat_id INTEGER REFERENCES chats(id) ON DELETE CASCADE,
			author_id INTEGER REFERENCES users(id),
			content TEXT NOT NULL,
			type VARCHAR(20) DEFAULT 'text' CHECK (type IN ('text', 'system', 'file')),
			timestamp TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS message_files (
			id SERIAL PRIMARY KEY,
			message_id INTEGER REFERENCES messages(id) ON DELETE CASCADE,
			file_name VARCHAR(255) NOT NULL,
			file_size BIGINT NOT NULL,
			file_type VARCHAR(100) NOT NULL,
			file_path VARCHAR(500) NOT NULL,
			uploaded_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS user_settings (
            id SERIAL PRIMARY KEY,
            user_id INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            theme VARCHAR(20) DEFAULT 'dark',
            language VARCHAR(10) DEFAULT 'ru',
            notify BOOLEAN DEFAULT true,
            sound BOOLEAN DEFAULT true,
            font_size INTEGER DEFAULT 14,
            avatar_url VARCHAR(500),
            density VARCHAR(20) DEFAULT 'comfortable',
            created_at TIMESTAMPTZ DEFAULT NOW(),
            updated_at TIMESTAMPTZ DEFAULT NOW()
        )`,
	}

	for _, query := range queries {
		_, err := s.db.Exec(query)
		if err != nil {
			return fmt.Errorf("error creating table: %v, query: %s", err, query)
		}
	}
	
	log.Println("✅ Tables created successfully!")
	return nil
}

func (s *PostgresStore) createDemoUser() error {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = 'admin'").Scan(&count)
	if err != nil {
		return err
	}
	
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
		_, err = s.db.Exec(
			"INSERT INTO users (username, email, password_hash, online) VALUES ($1, $2, $3, $4)",
			"admin", "admin@example.com", string(hashedPassword), true,
		)
		if err != nil {
			return err
		}
		log.Println("✅ Demo user 'admin' created with password 'admin'")
	}

	// Создаем еще тестовых пользователей
	testUsers := []struct {
		username string
		email    string
		password string
	}{
		{"user1", "user1@example.com", "password1"},
		{"user2", "user2@example.com", "password2"},
		{"user3", "user3@example.com", "password3"},
	}

	for _, testUser := range testUsers {
		var userCount int
		s.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = $1", testUser.username).Scan(&userCount)
		if userCount == 0 {
			hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(testUser.password), bcrypt.DefaultCost)
			s.db.Exec(
				"INSERT INTO users (username, email, password_hash, online) VALUES ($1, $2, $3, $4)",
				testUser.username, testUser.email, string(hashedPassword), false,
			)
		}
	}
	
	return nil
}

// Методы для работы с пользователями
func (s *PostgresStore) GetUserByUsername(username string) (*User, error) {
	var user User
	err := s.db.QueryRow(
		"SELECT id, username, email, password_hash, online, created_at FROM users WHERE username = $1",
		username,
	).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Online, &user.CreatedAt)
	
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *PostgresStore) CreateUser(username, email, password string) (*User, error) {
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }
    
    var user User
    err = s.db.QueryRow(
        `INSERT INTO users (username, email, password_hash, online) 
         VALUES ($1, $2, $3, $4) 
         RETURNING id, username, email, online, created_at`,
        username, email, string(hashedPassword), true,
    ).Scan(&user.ID, &user.Username, &user.Email, &user.Online, &user.CreatedAt)
    
    if err != nil {
        return nil, err
    }
    
    // Создаем настройки по умолчанию для нового пользователя
    s.CreateDefaultSettings(user.ID)
    
    return &user, nil
}

func (s *PostgresStore) UpdateUserOnlineStatus(userID int, online bool) error {
	_, err := s.db.Exec(
		"UPDATE users SET online = $1 WHERE id = $2",
		online, userID,
	)
	return err
}

// Получение списка пользователей (исключая указанного)
func (s *PostgresStore) GetUsers(excludeUserID int) ([]User, error) {
	query := "SELECT id, username, email, online, created_at FROM users WHERE id != $1 ORDER BY username"
	rows, err := s.db.Query(query, excludeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Online, &user.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// Получение чатов пользователя
func (s *PostgresStore) GetUserChats(userID int) ([]map[string]interface{}, error) {
	query := `
		SELECT c.id, c.name, c.type, c.created_at,
			   COUNT(cm.user_id) as member_count
		FROM chats c
		JOIN chat_members cm ON c.id = cm.chat_id
		WHERE cm.user_id = $1
		GROUP BY c.id, c.name, c.type, c.created_at
		ORDER BY c.created_at DESC
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chats []map[string]interface{}
	for rows.Next() {
		var chatID int
		var chatName string
		var chatType string
		var createdAt time.Time
		var memberCount int

		err := rows.Scan(&chatID, &chatName, &chatType, &createdAt, &memberCount)
		if err != nil {
			return nil, err
		}

		// Получаем участников чата
		members, _ := s.getChatMembers(chatID)

		chatData := map[string]interface{}{
			"id":        chatID,
			"name":      chatName,
			"type":      chatType,
			"createdAt": createdAt,
			"members":   members,
			"memberCount": memberCount,
		}

		// Получаем последнее сообщение для чата
		lastMessage, _ := s.getLastChatMessage(chatID)
		if lastMessage != nil {
			chatData["lastMessage"] = lastMessage
		}

		chats = append(chats, chatData)
	}

	return chats, nil
}

// Вспомогательный метод для получения участников чата
func (s *PostgresStore) getChatMembers(chatID int) ([]string, error) {
	query := `
		SELECT u.id 
		FROM users u
		JOIN chat_members cm ON u.id = cm.user_id
		WHERE cm.chat_id = $1
	`
	rows, err := s.db.Query(query, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []string
	for rows.Next() {
		var userID int
		err := rows.Scan(&userID)
		if err != nil {
			return nil, err
		}
		members = append(members, strconv.Itoa(userID))
	}

	return members, nil
}

// Вспомогательный метод для получения последнего сообщения чата
func (s *PostgresStore) getLastChatMessage(chatID int) (map[string]interface{}, error) {
	var messageID int
	var authorID int
	var authorName string
	var content string
	var timestamp time.Time

	err := s.db.QueryRow(`
		SELECT m.id, m.author_id, u.username, m.content, m.timestamp
		FROM messages m
		JOIN users u ON m.author_id = u.id
		WHERE m.chat_id = $1
		ORDER BY m.timestamp DESC
		LIMIT 1
	`, chatID).Scan(&messageID, &authorID, &authorName, &content, &timestamp)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Нет сообщений
		}
		return nil, err
	}

	return map[string]interface{}{
		"id":        messageID,
		"authorId":  authorID,
		"author":    authorName,
		"content":   content,
		"timestamp": timestamp.Unix(),
	}, nil
}

// Создание чата с валидацией
// Создание чата с валидацией (исправленная версия с правильным именем)
func (s *PostgresStore) CreateChat(name, chatType string, memberIDs []int, creatorID int) (map[string]interface{}, error) {
    log.Printf("🔄 Store: Создание чата: name=%s, type=%s, members=%v, creator=%d", name, chatType, memberIDs, creatorID)
    
    // ВАЛИДАЦИЯ: для личных чатов - только 2 участника
    if chatType == "direct" {
        if len(memberIDs) != 1 { // creatorID + 1 участник = 2 человека
            return nil, fmt.Errorf("личный чат возможен только с одним участником")
        }
        
        // Проверяем, не существует ли уже такой личный чат
        var existingChatID int
        err := s.db.QueryRow(`
            SELECT c.id FROM chats c
            JOIN chat_members cm1 ON c.id = cm1.chat_id
            JOIN chat_members cm2 ON c.id = cm2.chat_id
            WHERE c.type = 'direct' 
            AND cm1.user_id = $1 
            AND cm2.user_id = $2
            LIMIT 1
        `, creatorID, memberIDs[0]).Scan(&existingChatID)
        
        if err == nil {
            // Чат уже существует - возвращаем существующий
            log.Printf("✅ Личный чат уже существует, возвращаем ID: %d", existingChatID)
            return s.GetChatForUser(existingChatID, creatorID)
        }
    }
    
    // Начинаем транзакцию
    tx, err := s.db.Begin()
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()

    // Для личных чатов НЕ используем переданное имя
    // Оставляем пустое имя, чтобы вычислять его динамически при получении
    var chatNameForDB string
    if chatType == "direct" {
        chatNameForDB = "" // Пустое имя для личных чатов
        log.Printf("🔧 Для личного чата установлено пустое имя в БД")
    } else {
        chatNameForDB = name
    }
    
    // Создаем чат
    var chatID int
    var createdAt time.Time
    err = tx.QueryRow(
        "INSERT INTO chats (name, type) VALUES ($1, $2) RETURNING id, created_at",
        chatNameForDB, chatType,
    ).Scan(&chatID, &createdAt)
    if err != nil {
        return nil, fmt.Errorf("ошибка создания чата: %v", err)
    }

    log.Printf("✅ Чат создан в БД: ID=%d, имя в БД='%s', тип=%s", chatID, chatNameForDB, chatType)

    // Добавляем создателя
    _, err = tx.Exec(
        "INSERT INTO chat_members (chat_id, user_id) VALUES ($1, $2)",
        chatID, creatorID,
    )
    if err != nil {
        return nil, fmt.Errorf("ошибка добавления создателя: %v", err)
    }

    // Добавляем участников
    for _, memberID := range memberIDs {
        if memberID == creatorID {
            continue
        }
        
        _, err = tx.Exec(
            "INSERT INTO chat_members (chat_id, user_id) VALUES ($1, $2)",
            chatID, memberID,
        )
        if err != nil {
            return nil, fmt.Errorf("ошибка добавления участника: %v", err)
        }
    }

    // Системное сообщение
    _, err = tx.Exec(
        "INSERT INTO messages (chat_id, author_id, content, type) VALUES ($1, $2, $3, $4)",
        chatID, creatorID, "Чат создан", "system",
    )

    err = tx.Commit()
    if err != nil {
        return nil, fmt.Errorf("ошибка сохранения: %v", err)
    }

    // Возвращаем чат с правильным именем для создателя
    return s.GetChatForUser(chatID, creatorID)
}

// Получение чата по ID
func (s *PostgresStore) getChatByID(chatID int) (map[string]interface{}, error) {
    var name, chatType string
    var createdAt time.Time
    
    err := s.db.QueryRow(
        "SELECT name, type, created_at FROM chats WHERE id = $1",
        chatID,
    ).Scan(&name, &chatType, &createdAt)
    if err != nil {
        return nil, err
    }

    members, _ := s.getChatMembers(chatID)
    
    chat := map[string]interface{}{
        "id":        chatID,
        "name":      name,
        "type":      chatType,
        "createdAt": createdAt,
        "members":   members,
    }
    
    return chat, nil
}

func (s *PostgresStore) CreateMessage(chatID, authorID int, content string, fileData *FileData) (map[string]interface{}, error) {
    log.Printf("🔄 Store: Создание сообщения chat=%d, author=%d, content=%s, file=%v", 
        chatID, authorID, content, fileData != nil)
    
    var messageID int
    var timestamp time.Time
    messageType := "text"

    // Получаем имя автора
    var authorUsername string
    err := s.db.QueryRow("SELECT username FROM users WHERE id = $1", authorID).Scan(&authorUsername)
    if err != nil {
        log.Printf("❌ Store: Ошибка получения имени автора %d: %v", authorID, err)
        return nil, fmt.Errorf("ошибка получения автора: %v", err)
    }

    // Если есть файл, меняем тип сообщения
    if fileData != nil {
        messageType = "file"
        // Если контент пустой, используем имя файла как контент
        if content == "" {
            content = fmt.Sprintf("Файл: %s", fileData.FileName)
        }
    }

    log.Printf("✅ Store: Автор найден: %s, тип сообщения: %s", authorUsername, messageType)

    // Начинаем транзакцию
    tx, err := s.db.Begin()
    if err != nil {
        return nil, fmt.Errorf("ошибка начала транзакции: %v", err)
    }
    defer tx.Rollback()

    // Создаем сообщение
    err = tx.QueryRow(
        "INSERT INTO messages (chat_id, author_id, content, type) VALUES ($1, $2, $3, $4) RETURNING id, timestamp",
        chatID, authorID, content, messageType,
    ).Scan(&messageID, &timestamp)
    if err != nil {
        log.Printf("❌ Store: Ошибка создания сообщения: %v", err)
        return nil, fmt.Errorf("ошибка создания сообщения: %v", err)
    }

    log.Printf("✅ Store: Сообщение создано ID=%d, тип=%s", messageID, messageType)

    // Если есть файл, сохраняем информацию о файле
    if fileData != nil && fileData.FileName != "" {
        _, err = tx.Exec(
            "INSERT INTO message_files (message_id, file_name, file_size, file_type, file_path) VALUES ($1, $2, $3, $4, $5)",
            messageID, fileData.FileName, fileData.FileSize, fileData.FileType, fileData.FileURL,
        )
        if err != nil {
            log.Printf("❌ Store: Ошибка сохранения информации о файле: %v", err)
            return nil, fmt.Errorf("ошибка сохранения файла: %v", err)
        }
        log.Printf("✅ Store: Информация о файле сохранена: %s", fileData.FileName)
    }

    // Коммитим транзакцию
    err = tx.Commit()
    if err != nil {
        log.Printf("❌ Store: Ошибка коммита транзакции: %v", err)
        return nil, fmt.Errorf("ошибка сохранения: %v", err)
    }

    // Получаем информацию о файле для ответа
    var finalFileData *FileData
    if fileData != nil {
        finalFileData = &FileData{
            FileName: fileData.FileName,
            FileSize: fileData.FileSize,
            FileType: fileData.FileType,
            FileURL:  fileData.FileURL,
        }
    }

    message := map[string]interface{}{
        "id":        messageID,
        "chatId":    chatID,
        "authorId":  authorID,
        "author":    authorUsername,
        "content":   content,
        "timestamp": timestamp,
        "type":      messageType,
        "fileData":  finalFileData,
    }

    return message, nil
}

// Получение сообщений чата (исправленная версия)
func (s *PostgresStore) GetChatMessages(chatID int) ([]map[string]interface{}, error) {
    log.Printf("🔄 Store: Получение сообщений чата: %d", chatID)
    
    query := `
        SELECT m.id, m.chat_id, m.author_id, u.username, m.content, m.timestamp, m.type,
               mf.file_name, mf.file_size, mf.file_type, mf.file_path
        FROM messages m
        JOIN users u ON m.author_id = u.id
        LEFT JOIN message_files mf ON m.id = mf.message_id
        WHERE m.chat_id = $1
        ORDER BY m.timestamp ASC
    `

    rows, err := s.db.Query(query, chatID)
    if err != nil {
        log.Printf("❌ Store: Ошибка получения сообщений: %v", err)
        return nil, err
    }
    defer rows.Close()

    var messages []map[string]interface{}
    for rows.Next() {
        var msgID int
        var msgChatID int
        var authorID int
        var author string
        var content string
        var timestamp time.Time
        var msgType string
        var fileName sql.NullString
        var fileSize sql.NullInt64
        var fileType sql.NullString
        var filePath sql.NullString

        err := rows.Scan(&msgID, &msgChatID, &authorID, &author, &content, &timestamp, &msgType, 
                         &fileName, &fileSize, &fileType, &filePath)
        if err != nil {
            log.Printf("❌ Store: Ошибка сканирования сообщения: %v", err)
            return nil, err
        }

        var fileData *FileData
        if fileName.Valid && fileName.String != "" {
            fileData = &FileData{
                FileName: fileName.String,
                FileSize: fileSize.Int64,
                FileType: fileType.String,
                FileURL:  filePath.String,
            }
        }

        message := map[string]interface{}{
            "id":        msgID,
            "chatId":    msgChatID,
            "authorId":  authorID,
            "author":    author,
            "content":   content,
            "timestamp": timestamp,
            "type":      msgType,
            "fileData":  fileData,
        }

        messages = append(messages, message)
    }

    log.Printf("✅ Store: Найдено сообщений: %d", len(messages))
    return messages, nil
}

// Удаление сообщения
func (s *PostgresStore) DeleteMessage(messageID int, userID int) error {
    log.Printf("🔄 Store: Удаление сообщения %d пользователем %d", messageID, userID)
    
    // Проверяем, что пользователь - автор сообщения
    var authorID int
    err := s.db.QueryRow(
        "SELECT author_id FROM messages WHERE id = $1",
        messageID,
    ).Scan(&authorID)
    
    if err != nil {
        log.Printf("❌ Store: Сообщение не найдено: %v", err)
        return fmt.Errorf("сообщение не найдено")
    }
    
    if authorID != userID {
        log.Printf("❌ Store: Пользователь %d не автор сообщения %d", userID, messageID)
        return fmt.Errorf("можно удалять только свои сообщения")
    }
    
    result, err := s.db.Exec("DELETE FROM messages WHERE id = $1", messageID)
    if err != nil {
        log.Printf("❌ Store: Ошибка удаления сообщения: %v", err)
        return fmt.Errorf("ошибка удаления сообщения: %v", err)
    }
    
    rowsAffected, _ := result.RowsAffected()
    log.Printf("✅ Store: Сообщение удалено, затронуто строк: %d", rowsAffected)
    return nil
}

// Удаление чата
func (s *PostgresStore) DeleteChat(chatID int, userID int) error {
    log.Printf("🔄 Store: Удаление чата %d пользователем %d", chatID, userID)
    
    // Проверяем, что пользователь участник чата
    var count int
    err := s.db.QueryRow(
        "SELECT COUNT(*) FROM chat_members WHERE chat_id = $1 AND user_id = $2",
        chatID, userID,
    ).Scan(&count)
    
    if err != nil {
        log.Printf("❌ Store: Ошибка проверки участника чата: %v", err)
        return fmt.Errorf("ошибка проверки доступа")
    }
    
    if count == 0 {
        log.Printf("❌ Store: Пользователь %d не участник чата %d", userID, chatID)
        return fmt.Errorf("чат не найден или нет доступа")
    }
    
    // Удаляем чат (каскадно удалятся сообщения и участники)
    result, err := s.db.Exec("DELETE FROM chats WHERE id = $1", chatID)
    if err != nil {
        log.Printf("❌ Store: Ошибка удаления чата: %v", err)
        return fmt.Errorf("ошибка удаления чата: %v", err)
    }
    
    rowsAffected, _ := result.RowsAffected()
    log.Printf("✅ Store: Чат удален, затронуто строк: %d", rowsAffected)
    return nil
}

// Поиск пользователей по имени
func (s *PostgresStore) SearchUsers(query string, excludeUserID int) ([]User, error) {
    searchQuery := "%" + query + "%"
    rows, err := s.db.Query(
        "SELECT id, username, email, online, created_at FROM users WHERE username ILIKE $1 AND id != $2 ORDER BY username LIMIT 10",
        searchQuery, excludeUserID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var user User
        err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Online, &user.CreatedAt)
        if err != nil {
            return nil, err
        }
        users = append(users, user)
    }

    return users, nil
}

// Вспомогательная функция для преобразования []int в []string
func intSliceToStringSlice(ints []int) []string {
    strs := make([]string, len(ints))
    for i, v := range ints {
        strs[i] = strconv.Itoa(v)
    }
    return strs
}

// Вспомогательная функция для получения пользователя по ID
func (s *PostgresStore) GetUserByID(userID int) (*User, error) {
    var user User
    err := s.db.QueryRow(
        "SELECT id, username, email, online, created_at FROM users WHERE id = $1",
        userID,
    ).Scan(&user.ID, &user.Username, &user.Email, &user.Online, &user.CreatedAt)
    
    if err != nil {
        return nil, err
    }
    return &user, nil
}

// Получение участников чата для отображения
func (s *PostgresStore) GetChatMembersDetailed(chatID int) ([]User, error) {
    query := `
        SELECT u.id, u.username, u.email, u.online, u.created_at
        FROM users u
        JOIN chat_members cm ON u.id = cm.user_id
        WHERE cm.chat_id = $1
        ORDER BY u.username
    `
    
    rows, err := s.db.Query(query, chatID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var user User
        err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Online, &user.CreatedAt)
        if err != nil {
            return nil, err
        }
        users = append(users, user)
    }

    return users, nil
}

// === НОВЫЕ МЕТОДЫ ДЛЯ НАСТРОЕК ПОЛЬЗОВАТЕЛЯ ===

// Получение настроек пользователя
// store.go - исправляем GetUserSettings
func (s *PostgresStore) GetUserSettings(userID int) (*UserSettings, error) {
    var settings UserSettings
    var avatarURL sql.NullString
    
    err := s.db.QueryRow(
        `SELECT id, user_id, theme, language, notify, sound, font_size, avatar_url, density 
         FROM user_settings WHERE user_id = $1`,
        userID,
    ).Scan(&settings.ID, &settings.UserID, &settings.Theme, &settings.Language,
        &settings.Notify, &settings.Sound, &settings.FontSize, &avatarURL, &settings.Density)
    
    if err == sql.ErrNoRows {
        // Создаем настройки по умолчанию
        return s.CreateDefaultSettings(userID)
    }
    
    if err != nil {
        return nil, err
    }
    
    // Преобразуем NullString в string
    if avatarURL.Valid {
        settings.AvatarURL = avatarURL.String
    } else {
        settings.AvatarURL = ""
    }
    
    return &settings, nil
}

// Создание настроек по умолчанию
func (s *PostgresStore) CreateDefaultSettings(userID int) (*UserSettings, error) {
    var settings UserSettings
    var avatarURL sql.NullString
    
    err := s.db.QueryRow(
        `INSERT INTO user_settings (user_id, theme, language, notify, sound, font_size, density) 
         VALUES ($1, 'dark', 'ru', true, true, 14, 'comfortable')
         RETURNING id, user_id, theme, language, notify, sound, font_size, avatar_url, density`,
        userID,
    ).Scan(&settings.ID, &settings.UserID, &settings.Theme, &settings.Language,
        &settings.Notify, &settings.Sound, &settings.FontSize, &avatarURL, &settings.Density)
    
    // Преобразуем NullString в string
    if avatarURL.Valid {
        settings.AvatarURL = avatarURL.String
    } else {
        settings.AvatarURL = ""
    }
    
    return &settings, err
}

// Обновление настроек
func (s *PostgresStore) UpdateUserSettings(settings *UserSettings) error {
    // Преобразуем пустую строку в NULL
    var avatarURL interface{}
    if settings.AvatarURL == "" {
        avatarURL = nil
    } else {
        avatarURL = settings.AvatarURL
    }
    
    _, err := s.db.Exec(
        `UPDATE user_settings 
         SET theme = $1, language = $2, notify = $3, sound = $4, 
             font_size = $5, avatar_url = $6, density = $7, updated_at = NOW()
         WHERE user_id = $8`,
        settings.Theme, settings.Language, settings.Notify, settings.Sound,
        settings.FontSize, avatarURL, settings.Density, settings.UserID,
    )
    return err
}

// Обновление имени пользователя
func (s *PostgresStore) UpdateUsername(userID int, newUsername string) error {
    _, err := s.db.Exec(
        "UPDATE users SET username = $1 WHERE id = $2",
        newUsername, userID,
    )
    return err
}

// Смена пароля
func (s *PostgresStore) ChangePassword(userID int, oldPasswordHash, newPasswordHash string) error {
    // Проверяем старый пароль
    var currentHash string
    err := s.db.QueryRow(
        "SELECT password_hash FROM users WHERE id = $1",
        userID,
    ).Scan(&currentHash)
    
    if err != nil {
        return err
    }
    
    if currentHash != oldPasswordHash {
        return fmt.Errorf("старый пароль неверен")
    }
    
    // Обновляем пароль
    _, err = s.db.Exec(
        "UPDATE users SET password_hash = $1 WHERE id = $2",
        newPasswordHash, userID,
    )
    return err
}

// Удаление аккаунта
func (s *PostgresStore) DeleteAccount(userID int, passwordHash string) error {
    // Проверяем пароль
    var currentHash string
    err := s.db.QueryRow(
        "SELECT password_hash FROM users WHERE id = $1",
        userID,
    ).Scan(&currentHash)
    
    if err != nil {
        return err
    }
    
    if currentHash != passwordHash {
        return fmt.Errorf("пароль неверен")
    }
    
    // Начинаем транзакцию
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Удаляем все связанные данные (каскадно через внешние ключи)
    _, err = tx.Exec("DELETE FROM users WHERE id = $1", userID)
    if err != nil {
        return err
    }
    
    return tx.Commit()
}

// store.go - добавим метод
func (s *PostgresStore) GetUserSettingsByID(userID int) (*UserSettings, error) {
    return s.GetUserSettings(userID)
}

func (s *PostgresStore) GetChatForUser(chatID, userID int) (map[string]interface{}, error) {
    var name, chatType string
    var createdAt time.Time
    
    err := s.db.QueryRow(
        "SELECT name, type, created_at FROM chats WHERE id = $1",
        chatID,
    ).Scan(&name, &chatType, &createdAt)
    if err != nil {
        return nil, err
    }

    // Для личных чатов вычисляем правильное название
    if chatType == "direct" {
        // Находим собеседника
        var otherUsername string
        err := s.db.QueryRow(`
            SELECT u.username 
            FROM users u
            JOIN chat_members cm ON u.id = cm.user_id
            WHERE cm.chat_id = $1 AND u.id != $2
            LIMIT 1
        `, chatID, userID).Scan(&otherUsername)
        
        if err == nil {
            name = otherUsername // Название = имя собеседника
        }
    }

    members, _ := s.getChatMembers(chatID)
    
    chat := map[string]interface{}{
        "id":        chatID,
        "name":      name,
        "type":      chatType,
        "createdAt": createdAt,
        "members":   members,
    }
    
    return chat, nil
}