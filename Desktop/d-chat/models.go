package main

import "time"

type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Online       bool      `json:"online"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Chat struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"createdAt"`
}

type Message struct {
	ID        int       `json:"id"`
	ChatID    int       `json:"chatId"`
	AuthorID  int       `json:"authorId"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	FileData  *FileData `json:"fileData,omitempty"`
}

type FileData struct {
	FileName string `json:"fileName"`
	FileSize int64  `json:"fileSize"`
	FileType string `json:"fileType"`
	FileURL  string `json:"fileUrl,omitempty"` 
}

type UserSettings struct {
    ID        int    `json:"id"`
    UserID    int    `json:"userId"`
    Theme     string `json:"theme"`     
    Language  string `json:"language"` 
    Notify    bool   `json:"notify"`    
    Sound     bool   `json:"sound"`     
    FontSize  int    `json:"fontSize"`  
    AvatarURL string `json:"avatarUrl"` 
    Density   string `json:"density"`  
}

type ChangePasswordRequest struct {
    OldPassword string `json:"oldPassword"`
    NewPassword string `json:"newPassword"`
}