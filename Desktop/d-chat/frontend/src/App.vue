<template>
  <div class="app" :class="[densityClass, themeClass]">
    <!-- Окно авторизации -->
    <div v-if="!currentUser" class="auth-container">
      <div class="auth-form">
        <h2>Вход в мессенджер</h2>
        
        <div class="tabs">
          <button 
            :class="['tab', { active: authTab === 'login' }]"
            @click="authTab = 'login'"
          >
            Вход
          </button>
          <button 
            :class="['tab', { active: authTab === 'register' }]"
            @click="authTab = 'register'"
          >
            Регистрация
          </button>
        </div>

        <form v-if="authTab === 'login'" @submit.prevent="login">
          <input v-model="loginData.username" placeholder="Имя пользователя" required>
          <input v-model="loginData.password" type="password" placeholder="Пароль" required>
          <button type="submit" class="btn-primary">Войти</button>
        </form>

        <form v-else @submit.prevent="register">
          <input v-model="registerData.username" placeholder="Имя пользователя" required>
          <input v-model="registerData.email" type="email" placeholder="Email" required>
          <input v-model="registerData.password" type="password" placeholder="Пароль" required>
          <button type="submit" class="btn-primary">Зарегистрироваться</button>
        </form>

        <div v-if="authError" class="error-message">{{ authError }}</div>
        
        <div class="demo-credentials">
          <p>Демо доступ: admin / admin</p>
        </div>
      </div>
    </div>

    <!-- Основной интерфейс мессенджера -->
    <div v-else class="messenger">
      <!-- Боковая панель с чатами -->
      <div class="sidebar">
        <div class="sidebar-header">
          <h3>Чаты</h3>
          <button @click="showCreateChat = true" class="btn-icon" title="Создать чат">
            +
          </button>
        </div>
        
        <div class="chats-list">
          <div 
            v-for="chat in chats" 
            :key="chat.id"
            :class="['chat-item', { active: activeChat?.id === chat.id }]"
            @click="selectChat(chat)"
            @contextmenu.prevent="showChatContext(chat, $event)"
          >
            <div class="chat-avatar" @click.stop="showChatInfo(chat)">
              <div v-if="getChatAvatar(chat)" class="avatar-image-small">
                <img :src="getChatAvatar(chat)" 
                     :alt="chat.name"
                     @error="(e) => handleChatAvatarError(e, chat.id)"
                     style="width: 100%; height: 100%; border-radius: 50%; object-fit: cover;">
              </div>
              <div v-else class="avatar-placeholder-small">
                {{ getChatAvatarLetter(chat) }}
              </div>
            </div>
            <div class="chat-info">
              <div class="chat-name">{{ getChatDisplayName(chat) }}</div>
              <div class="last-message" v-if="chat.lastMessage">
                <span class="last-message-author">{{ chat.lastMessage.author }}:</span>
                <span class="last-message-text">{{ formatLastMessage(chat.lastMessage.content) }}</span>
              </div>
              <div class="chat-meta" v-else>
                Чат создан
              </div>
            </div>
          </div>
        </div>

        <div class="user-profile">
          <div class="user-info-with-avatar">
            <div class="user-avatar-small" @click="openSettings">
              <div v-if="userSettings?.avatarUrl && userSettings.avatarUrl.trim() !== ''" class="avatar-image-small">
                <img :src="getAvatarUrl(userSettings.avatarUrl)" 
                     :alt="currentUser.username"
                     @error="handleProfileAvatarError"
                     style="width: 100%; height: 100%; border-radius: 50%; object-fit: cover;">
              </div>
              <div v-else class="avatar-placeholder-small">
                {{ currentUser.username.charAt(0).toUpperCase() }}
              </div>
            </div>
            <div class="user-info">
              <strong>{{ currentUser.username }}</strong>
              <span class="user-status">online</span>
            </div>
          </div>
          <div class="user-actions">
            <button @click="openSettings" class="btn-icon" title="Настройки">
              ⚙️
            </button>
            <button @click="logout" class="btn-logout" title="Выйти">🚪</button>
          </div>
        </div>
      </div>

      <!-- Область сообщений -->
      <div class="chat-area">
        <div v-if="activeChat" class="chat-container">
          <div class="chat-header">
            <h3>{{ activeChat.name }}</h3>
            <div class="chat-members">
              {{ activeChat.memberCount || activeChat.members.length }} участников
            </div>
          </div>

          <div class="messages-wrapper">
            <div class="messages-container" ref="messagesContainer">
              <div 
                v-for="message in messages" 
                :key="message.id"
                :class="['message', { own: String(message.authorId) === String(currentUser.id) }]"
              >
                <div class="message-avatar" @click="showUserProfile(message.authorId)">
                  <div v-if="getMessageAvatar(message.authorId)" class="avatar-image-small">
                    <img :src="getMessageAvatar(message.authorId)" 
                         :alt="message.author"
                         @error="(e) => handleMessageAvatarError(e, message.authorId)"
                         style="width: 100%; height: 100%; border-radius: 50%; object-fit: cover;">
                  </div>
                  <div v-else class="avatar-placeholder-small">
                    {{ message.author.charAt(0).toUpperCase() }}
                  </div>
                </div>
                <div class="message-content">
                  <div class="message-header">
                    <span class="message-author">{{ message.author }}</span>
                    <span class="message-time">
                      {{ formatTime(message.timestamp) }}
                    </span>
                  </div>
                  
                  <!-- Текстовое сообщение -->
                  <div 
                    v-if="message.type === 'text' || message.type === 'system'"
                    class="message-text"
                    @contextmenu.prevent="showMessageContext(message, $event)"
                  >
                    {{ message.content }}
                    <button 
                      v-if="String(message.authorId) === String(currentUser.id) && message.type === 'text'" 
                      class="message-delete-btn"
                      @click="deleteMessage(message)"
                      title="Удалить сообщение"
                    >
                      ×
                    </button>
                  </div>
                  
                  <!-- Файловое сообщение -->
                  <div 
                    v-else-if="message.type === 'file' && message.fileData"
                    class="file-message"
                    @contextmenu.prevent="showMessageContext(message, $event)"
                  >
                    <div class="file-info">
                      <div class="file-icon">
                        📎
                      </div>
                      <div class="file-details">
                        <div class="file-name">{{ message.fileData.fileName }}</div>
                        <div class="file-size">{{ formatFileSize(message.fileData.fileSize) }}</div>
                      </div>
                      <button 
                        class="file-download-btn"
                        @click="downloadFile(message.fileData)"
                        title="Скачать файл"
                      >
                        ⬇️
                      </button>
                    </div>
                    <div v-if="message.content && message.content !== message.fileData.fileName" class="file-caption">
                      {{ message.content }}
                    </div>
                    <button 
                      v-if="String(message.authorId) === String(currentUser.id)" 
                      class="message-delete-btn"
                      @click="deleteMessage(message)"
                      title="Удалить сообщение"
                    >
                      ×
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="message-input-container">
            <div class="input-actions">
              <input
                type="file"
                ref="fileInput"
                @change="handleFileSelect"
                style="display: none"
                multiple
              />
              <button 
                @click="triggerFileInput" 
                class="file-attach-btn"
                title="Прикрепить файл"
              >
                📎
              </button>
              <div v-if="selectedFiles.length > 0" class="selected-files">
                <div 
                  v-for="(file, index) in selectedFiles" 
                  :key="index"
                  class="selected-file"
                >
                  <span class="file-name">{{ file.name }}</span>
                  <button @click="removeFile(index)" class="remove-file">×</button>
                </div>
              </div>
            </div>
            <input 
              v-model="newMessage" 
              @keypress.enter="sendMessage"
              placeholder="Введите сообщение..."
              class="message-input"
            />
            <button @click="sendMessage" class="send-button">Отправить</button>
          </div>
        </div>

        <div v-else class="no-chat-selected">
          <h3>Выберите чат для начала общения</h3>
          <p>или создайте новый чат</p>
        </div>
      </div>
    </div>

    <!-- Модальное окно создания чата с поиском -->
    <div v-if="showCreateChat" class="modal-overlay">
      <div class="modal">
        <h3>Создать новый чат</h3>
        
        <div class="form-group">
          <label>Тип чата:</label>
          <select v-model="newChatType" @change="onChatTypeChange" class="modal-input">
            <option value="direct">Личный чат</option>
            <option value="group">Групповой чат</option>
          </select>
        </div>

        <div class="form-group" v-if="newChatType === 'group'">
          <label>Название группы:</label>
          <input 
            v-model="newChatName" 
            placeholder="Введите название группы" 
            class="modal-input"
          >
        </div>

        <div class="form-group">
          <label>Поиск пользователей:</label>
          <input 
            v-model="searchQuery"
            @input="onSearchUsers"
            placeholder="Введите имя пользователя..."
            class="modal-input search-input"
          >
          <div class="search-results" v-if="searchResults.length > 0">
            <div 
              v-for="user in searchResults" 
              :key="user.id"
              class="search-result-item"
              @click="addUserToChat(user)"
            >
              <div class="user-info">
                <span class="username">{{ user.username }}</span>
                <span :class="['status', user.online ? 'online' : 'offline']"></span>
              </div>
              <span class="add-button">+</span>
            </div>
          </div>
        </div>

        <div class="form-group" v-if="selectedUsers.length > 0">
          <label>Выбранные пользователи:</label>
          <div class="selected-users">
            <div 
              v-for="user in selectedUsers" 
              :key="user.id"
              class="selected-user"
            >
              {{ user.username }}
              <button @click="removeUserFromChat(user.id)" class="remove-user">×</button>
            </div>
          </div>
          <div v-if="newChatType === 'direct' && selectedUsers.length > 1" class="error-text">
            Для личного чата можно выбрать только одного пользователя
          </div>
        </div>

        <div class="modal-actions">
          <button 
            @click="createChat" 
            class="btn-primary"
            :disabled="!canCreateChat"
          >
            {{ createButtonText }}
          </button>
          <button @click="cancelCreateChat" class="btn-secondary">
            Отмена
          </button>
        </div>
      </div>
    </div>

    <!-- Модальное окно настроек -->
    <div v-if="showSettings" class="modal-overlay">
      <div class="modal settings-modal">
        <div class="settings-header">
          <h3>{{ $t('settings.title') }}</h3>
          <button @click="closeSettings" class="close-btn">×</button>
        </div>
        
        <div class="settings-tabs">
          <button 
            :class="['settings-tab', { active: settingsTab === 'profile' }]"
            @click="settingsTab = 'profile'"
          >
            👤 {{ $t('settings.profile') }}
          </button>
          <button 
            :class="['settings-tab', { active: settingsTab === 'appearance' }]"
            @click="settingsTab = 'appearance'"
          >
            🎨 {{ $t('settings.appearance') }}
          </button>
          <button 
            :class="['settings-tab', { active: settingsTab === 'notifications' }]"
            @click="settingsTab = 'notifications'"
          >
            🔔 {{ $t('settings.notifications') }}
          </button>
          <button 
            :class="['settings-tab', { active: settingsTab === 'account' }]"
            @click="settingsTab = 'account'"
          >
            ⚙️ {{ $t('settings.account') }}
          </button>
        </div>
        
        <div class="settings-content">
          <!-- Вкладка профиля -->
          <div v-if="settingsTab === 'profile'" class="tab-content">
            <div class="avatar-section">
              <div class="avatar-preview">
                <div v-if="userSettings?.avatarUrl && userSettings.avatarUrl.trim() !== ''" class="avatar-image">
                  <img :src="getAvatarUrl(userSettings.avatarUrl)" 
                       alt="Аватар" 
                       @error="handleAvatarError"
                       style="width: 100%; height: 100%; object-fit: cover;">
                </div>
                <div v-else class="avatar-placeholder">
                  {{ currentUser.username.charAt(0).toUpperCase() }}
                </div>
              </div>
              <div class="avatar-actions">
                <input 
                  type="file" 
                  ref="avatarInput"
                  @change="handleAvatarSelect"
                  accept="image/*"
                  style="display: none"
                >
                <button @click="triggerAvatarInput" class="btn-secondary">
                  📷 {{ $t('settings.uploadAvatar') }}
                </button>
                <button 
                  v-if="userSettings?.avatarUrl && userSettings.avatarUrl.trim() !== ''"
                  @click="removeAvatar"
                  class="btn-danger"
                >
                  🗑️ {{ $t('settings.deleteAvatar') }}
                </button>
              </div>
            </div>
            
            <div class="form-group">
              <label>{{ $t('settings.username') }}</label>
              
              <!-- Режим просмотра текущего имени -->
              <div v-if="!isEditingUsername" class="username-view">
                <div class="current-username-display">
                  <span class="current-username-label">Текущее имя:</span>
                  <span class="current-username-value">{{ currentUser.username }}</span>
                </div>
                <button @click="startEditingUsername" class="btn-secondary">
                  ✏️ {{ $t('common.edit') }}
                </button>
              </div>
              
              <!-- Режим редактирования имени -->
              <div v-else class="username-edit">
                <div class="input-with-button">
                  <input 
                    v-model="newUsername"
                    type="text"
                    class="modal-input"
                    :class="{ 'input-error': usernameError }"
                    placeholder="Введите новое имя пользователя"
                    @keyup.enter="updateUsername"
                  >
                  <div class="username-edit-actions">
                    <button 
                      @click="updateUsername"
                      class="btn-primary"
                      :disabled="!newUsername.trim() || newUsername === currentUser.username"
                    >
                      {{ $t('common.save') }}
                    </button>
                    <button @click="cancelEditingUsername" class="btn-secondary">
                      {{ $t('common.cancel') }}
                    </button>
                  </div>
                </div>
                <div v-if="usernameError" class="error-text">{{ usernameError }}</div>
                <div v-if="usernameSuccess" class="success-text">{{ usernameSuccess }}</div>
                <div class="username-hint">
                  Имя пользователя должно содержать от 3 до 20 символов
                </div>
              </div>
            </div>
            
            <div class="user-info-display">
              <div class="info-item">
                <span class="info-label">{{ $t('settings.email') }}:</span>
                <span class="info-value">{{ currentUser.email }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('settings.registrationDate') }}:</span>
                <span class="info-value">{{ formatDate(currentUser.createdAt) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('settings.status') }}:</span>
                <span class="info-value online">online</span>
              </div>
            </div>
          </div>
          
          <!-- Вкладка внешнего вида -->
          <div v-if="settingsTab === 'appearance'" class="tab-content">
            <div class="form-group">
              <label>{{ $t('settings.theme') }}</label>
              <div class="theme-selector">
                <div 
                  v-for="theme in themes"
                  :key="theme.value"
                  :class="['theme-option', { active: userSettings?.theme === theme.value }]"
                  @click="changeTheme(theme.value)"
                >
                  <div class="theme-preview" :class="theme.value">
                    <div class="theme-demo">
                      <div class="demo-header"></div>
                      <div class="demo-sidebar"></div>
                      <div class="demo-chat"></div>
                    </div>
                  </div>
                  <div class="theme-name">{{ theme.label }}</div>
                </div>
              </div>
            </div>
            
            <div class="form-group">
              <label>{{ $t('settings.language') }}</label>
              <select v-model="userSettings.language" @change="changeLanguage" class="modal-input">
                <option value="ru">Русский</option>
                <option value="en">English</option>
              </select>
            </div>
            
            <div class="form-group">
              <label>{{ $t('settings.fontSize') }}: {{ userSettings?.fontSize }}px</label>
              <input 
                type="range" 
                v-model.number="userSettings.fontSize"
                min="12"
                max="24"
                step="1"
                @input="applyFontSize(userSettings.fontSize)"
                @change="saveSettings"
                class="range-input"
              >
              <div class="font-size-preview" :style="{ fontSize: userSettings?.fontSize + 'px' }">
                {{ $t('settings.fontSizeExample') }}
              </div>
            </div>
            
            <div class="form-group">
              <label>{{ $t('settings.density') }}</label>
              <div class="density-selector">
                <button 
                  :class="['density-btn', { active: userSettings?.density === 'compact' }]"
                  @click="changeDensity('compact')"
                >
                  {{ $t('settings.compact') }}
                </button>
                <button 
                  :class="['density-btn', { active: userSettings?.density === 'comfortable' }]"
                  @click="changeDensity('comfortable')"
                >
                  {{ $t('settings.comfortable') }}
                </button>
                <button 
                  :class="['density-btn', { active: userSettings?.density === 'spacious' }]"
                  @click="changeDensity('spacious')"
                >
                  {{ $t('settings.spacious') }}
                </button>
              </div>
            </div>
          </div>
          
          <!-- Вкладка уведомлений -->
          <div v-if="settingsTab === 'notifications'" class="tab-content">
            <div class="form-group">
              <label class="checkbox-label">
                <input 
                  type="checkbox" 
                  v-model="userSettings.notify"
                  @change="saveSettings"
                >
                <span>{{ $t('settings.enableNotifications') }}</span>
              </label>
              <div class="help-text">{{ $t('settings.notificationsHelp') }}</div>
            </div>
            
            <div class="form-group">
              <label class="checkbox-label">
                <input 
                  type="checkbox" 
                  v-model="userSettings.sound"
                  @change="saveSettings"
                  :disabled="!userSettings.notify"
                >
                <span>{{ $t('settings.soundNotifications') }}</span>
              </label>
              <div class="help-text">{{ $t('settings.soundNotificationsHelp') }}</div>
            </div>
            
            <div class="form-group">
              <label class="checkbox-label">
                <input 
                  type="checkbox" 
                  v-model="desktopNotifications"
                  @change="toggleDesktopNotifications"
                >
                <span>{{ $t('settings.desktopNotifications') }}</span>
              </label>
              <div class="help-text">{{ $t('settings.desktopNotificationsHelp') }}</div>
            </div>
            
            <div class="form-group">
              <label class="checkbox-label">
                <input 
                  type="checkbox" 
                  v-model="notificationPreview"
                  @change="saveNotificationSettings"
                >
                <span>{{ $t('settings.showMessagePreview') }}</span>
              </label>
              <div class="help-text">{{ $t('settings.messagePreviewHelp') }}</div>
            </div>
            
            <div class="form-group">
              <label>{{ $t('settings.mutedChats') }}</label>
              <div class="muted-chats">
                <div v-for="chat in mutedChats" :key="chat.id" class="muted-chat">
                  {{ chat.name }}
                  <button @click="unmuteChat(chat.id)" class="unmute-btn">🔊</button>
                </div>
                <div v-if="mutedChats.length === 0" class="no-muted">
                  {{ $t('settings.noMutedChats') }}
                </div>
              </div>
            </div>
          </div>
          
          <!-- Вкладка аккаунта -->
          <div v-if="settingsTab === 'account'" class="tab-content">
            <div class="form-group">
              <h4>{{ $t('settings.changePassword') }}</h4>
              <input 
                v-model="passwordData.oldPassword"
                type="password"
                :placeholder="$t('settings.currentPassword')"
                class="modal-input"
              >
              <input 
                v-model="passwordData.newPassword"
                type="password"
                :placeholder="$t('settings.newPassword')"
                class="modal-input"
              >
              <input 
                v-model="passwordData.confirmPassword"
                type="password"
                :placeholder="$t('settings.confirmPassword')"
                class="modal-input"
              >
              <div v-if="passwordError" class="error-text">{{ passwordError }}</div>
              <div v-if="passwordSuccess" class="success-text">{{ passwordSuccess }}</div>
              <button 
                @click="changePassword"
                class="btn-primary"
                :disabled="!canChangePassword"
              >
                {{ $t('settings.changePasswordButton') }}
              </button>
            </div>
            
            <div class="form-group danger-zone">
              <h4>{{ $t('settings.dangerZone') }}</h4>
              <div class="danger-actions">
                <button @click="exportData" class="btn-secondary">
                  📤 {{ $t('settings.exportData') }}
                </button>
                <button @click="showDeleteAccount = true" class="btn-danger">
                  🗑️ {{ $t('settings.deleteAccount') }}
                </button>
              </div>
            </div>
            
            <div class="session-info">
              <h4>{{ $t('settings.activeSessions') }}</h4>
              <div class="sessions">
                <div class="session">
                  <div class="session-details">
                    <strong>{{ $t('settings.currentDevice') }}</strong>
                    <div class="session-meta">
                      <span class="session-browser">Chrome • Windows</span>
                      <span class="session-time">{{ $t('settings.currentlyActive') }}</span>
                    </div>
                  </div>
                  <button @click="logoutAllSessions" class="btn-secondary">
                    {{ $t('settings.logoutAllSessions') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Модальное окно удаления аккаунта -->
    <div v-if="showDeleteAccount" class="modal-overlay">
      <div class="modal delete-modal">
        <h3>{{ $t('settings.deleteAccount') }}</h3>
        <div class="warning-message">
          ⚠️ {{ $t('settings.deleteWarning') }}:
          <ul>
            <li>{{ $t('settings.deleteAllMessages') }}</li>
            <li>{{ $t('settings.deleteAllChats') }}</li>
            <li>{{ $t('settings.deleteProfileSettings') }}</li>
            <li>{{ $t('settings.deleteActivityHistory') }}</li>
          </ul>
        </div>
        <input 
          v-model="deletePassword"
          type="password"
          :placeholder="$t('settings.confirmPasswordDelete')"
          class="modal-input"
        >
        <div v-if="deleteError" class="error-text">{{ deleteError }}</div>
        <div class="modal-actions">
          <button 
            @click="confirmDeleteAccount"
            class="btn-danger"
            :disabled="!deletePassword"
          >
            {{ $t('settings.deleteAccount') }}
          </button>
          <button @click="showDeleteAccount = false" class="btn-secondary">
            {{ $t('common.cancel') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Контекстное меню для сообщений -->
    <div v-if="showMessageContextMenu" class="context-menu" :style="contextMenuStyle">
      <div class="context-item delete" @click="deleteMessageContext()">🗑️ {{ $t('context.deleteMessage') }}</div>
      <div class="context-item cancel" @click="hideMessageContext()">❌ {{ $t('common.cancel') }}</div>
    </div>

    <!-- Контекстное меню для чатов -->
    <div v-if="showChatContextMenu" class="context-menu" :style="chatContextMenuStyle">
      <div class="context-item delete" @click="deleteChatContext()">🗑️ {{ $t('context.deleteChat') }}</div>
      <div class="context-item cancel" @click="hideChatContext()">❌ {{ $t('common.cancel') }}</div>
    </div>
  </div>
</template>

<script>
// Локализация
const i18n = {
  ru: {
    common: {
      save: 'Сохранить',
      cancel: 'Отмена',
      edit: 'Редактировать'
    },
    settings: {
      title: 'Настройки пользователя',
      profile: 'Профиль',
      appearance: 'Внешний вид',
      notifications: 'Уведомления',
      account: 'Аккаунт',
      uploadAvatar: 'Загрузить аватар',
      deleteAvatar: 'Удалить аватар',
      username: 'Имя пользователя',
      email: 'Email',
      registrationDate: 'Дата регистрации',
      status: 'Статус',
      theme: 'Тема приложения',
      language: 'Язык',
      fontSize: 'Размер шрифта',
      fontSizeExample: 'Пример текста с выбранным размером шрифта',
      density: 'Плотность интерфейса',
      compact: 'Компактный',
      comfortable: 'Комфортный',
      spacious: 'Просторный',
      enableNotifications: 'Включить уведомления',
      notificationsHelp: 'Показывать уведомления о новых сообщениях',
      soundNotifications: 'Звуковые уведомления',
      soundNotificationsHelp: 'Воспроизводить звук при новом сообщении',
      desktopNotifications: 'Desktop-уведомления',
      desktopNotificationsHelp: 'Показывать уведомления вне приложения',
      showMessagePreview: 'Показывать превью сообщений',
      messagePreviewHelp: 'Отображать текст сообщения в уведомлениях',
      mutedChats: 'Тишина в чатах',
      noMutedChats: 'Нет заглушенных чатов',
      changePassword: 'Смена пароля',
      currentPassword: 'Текущий пароль',
      newPassword: 'Новый пароль',
      confirmPassword: 'Подтвердите новый пароль',
      changePasswordButton: 'Сменить пароль',
      dangerZone: 'Опасная зона',
      exportData: 'Экспорт данных',
      deleteAccount: 'Удалить аккаунт',
      activeSessions: 'Активные сессии',
      currentDevice: 'Текущее устройство',
      currentlyActive: 'Сейчас активна',
      logoutAllSessions: 'Завершить все сессии',
      deleteWarning: 'Это действие необратимо! Все ваши данные будут удалены',
      deleteAllMessages: 'Все сообщения',
      deleteAllChats: 'Все чаты',
      deleteProfileSettings: 'Настройки профиля',
      deleteActivityHistory: 'История активности',
      confirmPasswordDelete: 'Введите ваш пароль для подтверждения'
    },
    context: {
      deleteMessage: 'Удалить сообщение',
      deleteChat: 'Удалить чат'
    }
  },
  en: {
    common: {
      save: 'Save',
      cancel: 'Cancel',
      edit: 'Edit'
    },
    settings: {
      title: 'User Settings',
      profile: 'Profile',
      appearance: 'Appearance',
      notifications: 'Notifications',
      account: 'Account',
      uploadAvatar: 'Upload Avatar',
      deleteAvatar: 'Delete Avatar',
      username: 'Username',
      email: 'Email',
      registrationDate: 'Registration Date',
      status: 'Status',
      theme: 'Application Theme',
      language: 'Language',
      fontSize: 'Font Size',
      fontSizeExample: 'Sample text with selected font size',
      density: 'Interface Density',
      compact: 'Compact',
      comfortable: 'Comfortable',
      spacious: 'Spacious',
      enableNotifications: 'Enable Notifications',
      notificationsHelp: 'Show notifications for new messages',
      soundNotifications: 'Sound Notifications',
      soundNotificationsHelp: 'Play sound on new message',
      desktopNotifications: 'Desktop Notifications',
      desktopNotificationsHelp: 'Show notifications outside the app',
      showMessagePreview: 'Show Message Preview',
      messagePreviewHelp: 'Display message text in notifications',
      mutedChats: 'Muted Chats',
      noMutedChats: 'No muted chats',
      changePassword: 'Change Password',
      currentPassword: 'Current Password',
      newPassword: 'New Password',
      confirmPassword: 'Confirm New Password',
      changePasswordButton: 'Change Password',
      dangerZone: 'Danger Zone',
      exportData: 'Export Data',
      deleteAccount: 'Delete Account',
      activeSessions: 'Active Sessions',
      currentDevice: 'Current Device',
      currentlyActive: 'Currently Active',
      logoutAllSessions: 'Logout All Sessions',
      deleteWarning: 'This action is irreversible! All your data will be deleted:',
      deleteAllMessages: 'All messages',
      deleteAllChats: 'All chats',
      deleteProfileSettings: 'Profile settings',
      deleteActivityHistory: 'Activity history',
      confirmPasswordDelete: 'Enter your password to confirm'
    },
    context: {
      deleteMessage: 'Delete Message',
      deleteChat: 'Delete Chat'
    }
  }
};

export default {
  data() {
    return {
      // Авторизация
      authTab: 'login',
      loginData: { username: '', password: '' },
      registerData: { username: '', email: '', password: '' },
      authError: '',
      
      // Пользователь и чаты
      currentUser: null,
      chats: [],
      availableUsers: [],
      
      // Активный чат и сообщения
      activeChat: null,
      messages: [],
      newMessage: '',
      
      // Создание чата
      showCreateChat: false,
      newChatName: '',
      newChatType: 'direct',
      searchQuery: '',
      searchResults: [],
      selectedUsers: [],
      
      // Контекстные меню
      showMessageContextMenu: false,
      contextMenuStyle: {},
      selectedMessage: null,

      showChatContextMenu: false,
      chatContextMenuStyle: {},
      selectedChat: null,

      // Файлы
      selectedFiles: [],

      // Настройки
      showSettings: false,
      settingsTab: 'profile',
      userSettings: null,
      
      // Редактирование имени пользователя
      isEditingUsername: false,
      newUsername: '',
      usernameError: '',
      usernameSuccess: '',
      
      // Темы
      themes: [
        { value: 'dark', label: 'Тёмная' },
        { value: 'light', label: 'Светлая' }
      ],
      
      // Уведомления
      desktopNotifications: false,
      notificationPreview: true,
      mutedChats: [],
      
      // Смена пароля
      passwordData: {
        oldPassword: '',
        newPassword: '',
        confirmPassword: ''
      },
      passwordError: '',
      passwordSuccess: '',
      
      // Удаление аккаунта
      showDeleteAccount: false,
      deletePassword: '',
      deleteError: '',

      // Кэши для аватарок
      userAvatarsCache: {},
    }
  },
  
  computed: {
    canCreateChat() {
      if (this.newChatType === 'direct') {
        return this.selectedUsers.length === 1
      } else {
        return this.selectedUsers.length >= 1 && this.newChatName.trim().length > 0
      }
    },
    
    createButtonText() {
      if (this.newChatType === 'direct') {
        return 'Создать личный чат'
      } else {
        return `Создать группу (${this.selectedUsers.length + 1} участников)`
      }
    },
    
    canChangePassword() {
      return this.passwordData.oldPassword &&
             this.passwordData.newPassword &&
             this.passwordData.confirmPassword &&
             this.passwordData.newPassword === this.passwordData.confirmPassword;
    },
    
    densityClass() {
      if (!this.userSettings || !this.userSettings.density) return '';
      return `density-${this.userSettings.density}`;
    },
    
    themeClass() {
      if (!this.userSettings || !this.userSettings.theme) return '';
      return `theme-${this.userSettings.theme}`;
    }
  },

  methods: {
    // Локализация
    $t(key) {
      const keys = key.split('.');
      let value = i18n[this.userSettings?.language || 'ru'];
      
      for (const k of keys) {
        if (value && value[k]) {
          value = value[k];
        } else {
          // Fallback to Russian
          const fallbackValue = i18n['ru'];
          const fallbackKeys = key.split('.');
          let result = fallbackValue;
          for (const fk of fallbackKeys) {
            result = result[fk];
          }
          return result || key;
        }
      }
      return value;
    },
    
    async login() {
      try {
        const result = await window.go.main.App.Login(
          this.loginData.username, 
          this.loginData.password
        );
        const response = JSON.parse(result);
        
        if (response.success) {
          this.currentUser = response.user;
          localStorage.setItem('currentUser', JSON.stringify(response.user));
          
          // Загружаем данные пользователя
          await this.loadUserData();
          
          // Загружаем настройки тоже!
          await this.loadUserSettings();
          
          this.authError = '';
          this.loginData = { username: '', password: '' };
        } else {
          this.authError = response.error;
        }
      } catch (error) {
        this.authError = 'Ошибка при входе';
        console.error('Login error:', error);
      }
    },
    
    async register() {
      try {
        const result = await window.go.main.App.Register(
          this.registerData.username,
          this.registerData.email,
          this.registerData.password
        );
        const response = JSON.parse(result);
        
        if (response.success) {
          this.currentUser = response.user;
          localStorage.setItem('currentUser', JSON.stringify(response.user));
          
          // Загружаем данные
          await this.loadUserData();
          
          // Загружаем настройки после регистрации
          await this.loadUserSettings();
          
          this.authError = '';
          this.registerData = { username: '', email: '', password: '' };
        } else {
          this.authError = response.error;
        }
      } catch (error) {
        this.authError = 'Ошибка при регистрации';
        console.error('Register error:', error);
      }
    },
    
    async loadUserData() {
      if (!this.currentUser) return;
  
      try {
        // Загружаем чаты
        const chatsData = await window.go.main.App.GetUserChats(this.currentUser.id);
        this.chats = JSON.parse(chatsData);
    
       // Загружаем ВСЕХ пользователей (исключая текущего)
        const usersData = await window.go.main.App.GetUsers(this.currentUser.id);
        this.availableUsers = JSON.parse(usersData);
    
        // Загружаем аватарки
        await this.loadChatMembersAvatars();
    
        console.log("Загружено чатов:", this.chats.length);
        console.log("Загружено пользователей:", this.availableUsers.length);
    
      } catch (error) {
        console.error('Ошибка загрузки данных:', error);
      }
    },

    // Загрузка настроек пользователя
    async loadUserSettings() {
      if (!this.currentUser) return;
      
      try {
        const result = await window.go.main.App.GetUserSettings(this.currentUser.id);
        const response = JSON.parse(result);
        
        if (response.success) {
          this.userSettings = response.settings;
          
          // Сохраняем аватарку текущего пользователя в кэш
          if (this.currentUser && this.userSettings.avatarUrl) {
            this.userAvatarsCache[this.currentUser.id] = this.userSettings.avatarUrl;
          }
          
          // ПРИМЕНЯЕМ НАСТРОЙКИ СРАЗУ ПОСЛЕ ЗАГРУЗКИ
          this.$nextTick(() => {
            if (this.userSettings.theme) {
              this.applyTheme(this.userSettings.theme);
            }
            if (this.userSettings.fontSize) {
              this.applyFontSize(this.userSettings.fontSize);
            }
            if (this.userSettings.density) {
              this.applyDensity(this.userSettings.density);
            }
          });
          
          console.log("✅ Настройки пользователя загружены:", this.userSettings);
        }
      } catch (error) {
        console.error('Ошибка загрузки настроек:', error);
      }
    },
    
    // Загрузка аватарок для участников чатов
    async loadChatMembersAvatars() {
      if (!this.chats || !this.currentUser) return;
      
      for (const chat of this.chats) {
        if (chat.type === 'direct' && chat.members && chat.members.length > 0) {
          // Находим ID собеседника
          const otherMemberId = chat.members.find(memberId => 
            String(memberId) !== String(this.currentUser.id)
          );
          
          if (otherMemberId && !this.userAvatarsCache[otherMemberId]) {
            try {
              const result = await window.go.main.App.GetUserSettings(otherMemberId);
              const response = JSON.parse(result);
              
              if (response.success && response.settings.avatarUrl) {
                this.userAvatarsCache[otherMemberId] = response.settings.avatarUrl;
              }
            } catch (error) {
              console.error(`Ошибка загрузки аватарки пользователя ${otherMemberId}:`, error);
            }
          }
        }
      }
    },
    
    async selectChat(chat) {
      this.activeChat = chat;
      try {
        const messagesData = await window.go.main.App.GetChatMessages(chat.id);
        this.messages = JSON.parse(messagesData);
        
        // Загружаем аватарки для авторов сообщений
        await this.loadMessageAuthorsAvatars();
        
        this.$nextTick(() => {
          this.scrollToBottom();
        });
      } catch (error) {
        console.error('Ошибка загрузки сообщений:', error);
      }
    },
    
    // Загрузка аватарок для авторов сообщений
    async loadMessageAuthorsAvatars() {
      if (!this.messages || !this.currentUser) return;
      
      const uniqueUserIds = [...new Set(this.messages.map(msg => msg.authorId))];
      
      for (const userId of uniqueUserIds) {
        if (userId !== this.currentUser.id && !this.userAvatarsCache[userId]) {
          try {
            const result = await window.go.main.App.GetUserSettings(userId);
            const response = JSON.parse(result);
            
            if (response.success && response.settings.avatarUrl) {
              this.userAvatarsCache[userId] = response.settings.avatarUrl;
            }
          } catch (error) {
            console.error(`Ошибка загрузки аватарки пользователя ${userId}:`, error);
          }
        }
      }
    },
    
    // Отправка сообщения
    async sendMessage() {
      if (!this.newMessage.trim() && this.selectedFiles.length === 0) return;
      
      try {
        let fileData = null;
        
        // Обрабатываем файлы если есть
        if (this.selectedFiles.length > 0) {
          const file = this.selectedFiles[0];
          fileData = await this.prepareFileData(file);
        }
        
        const result = await window.go.main.App.SendMessage(
          this.activeChat.id,
          this.currentUser.id,
          this.newMessage,
          fileData
        );
        const response = JSON.parse(result);
        
        if (response.success) {
          this.messages.push(response.message);
          this.newMessage = '';
          this.selectedFiles = [];
          this.$nextTick(() => {
            this.scrollToBottom();
          });
          await this.loadUserData();
        }
      } catch (error) {
        console.error('Ошибка отправки:', error);
      }
    },

    // Подготовка данных файла для отправки
    async prepareFileData(file) {
      return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = (e) => {
          const base64 = e.target.result.split(',')[1];
          resolve({
            fileName: file.name,
            fileSize: file.size,
            fileType: file.type,
            fileContent: base64
          });
        };
        reader.onerror = reject;
        reader.readAsDataURL(file);
      });
    },

    // Выбор файла
    triggerFileInput() {
      this.$refs.fileInput.click();
    },

    // Обработка выбора файла
    handleFileSelect(event) {
      const files = Array.from(event.target.files);
      this.selectedFiles = [...this.selectedFiles, ...files];
      event.target.value = '';
    },

    // Удаление файла из списка
    removeFile(index) {
      this.selectedFiles.splice(index, 1);
    },

    // Скачивание файла
    async downloadFile(fileData) {
      try {
        const fileContent = await window.go.main.App.GetFile(fileData.fileUrl);
        if (fileContent) {
          const binary = atob(fileContent);
          const array = new Uint8Array(binary.length);
          for (let i = 0; i < binary.length; i++) {
            array[i] = binary.charCodeAt(i);
          }
          const blob = new Blob([array], { type: fileData.fileType });
          const url = URL.createObjectURL(blob);
          const a = document.createElement('a');
          a.href = url;
          a.download = fileData.fileName;
          document.body.appendChild(a);
          a.click();
          document.body.removeChild(a);
          URL.revokeObjectURL(url);
        }
      } catch (error) {
        console.error('Ошибка скачивания файла:', error);
        alert('Ошибка при скачивании файла');
      }
    },

    // Форматирование размера файла
    formatFileSize(bytes) {
      if (bytes === 0) return '0 Bytes';
      const k = 1024;
      const sizes = ['Bytes', 'KB', 'MB', 'GB'];
      const i = Math.floor(Math.log(bytes) / Math.log(k));
      return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
    },

    // Форматирование последнего сообщения для боковой панели
    formatLastMessage(content) {
      if (!content) return '';
      
      const maxLength = 35;
      if (content.length > maxLength) {
        return content.substring(0, maxLength) + '...';
      }
      return content;
    },

    // Получение аватара для чата (буква)
    getChatAvatarLetter(chat) {
      if (chat.type === 'direct') {
        const displayName = this.getChatDisplayName(chat);
        return displayName.charAt(0).toUpperCase();
      } else {
        return chat.name.charAt(0).toUpperCase();
      }
    },

    // Получение URL аватарки с обработкой base64 и обычных URL
    getAvatarUrl(avatarUrl) {
      if (!avatarUrl) return '';
  
      // Если это base64 Data URL, возвращаем как есть
      if (avatarUrl.startsWith('data:')) {
        return avatarUrl;
      }
  
      // Если это просто имя файла, добавляем путь к аватаркам
      if (!avatarUrl.includes('://')) {
        return `/avatars/${avatarUrl}`;
      }
  
      return avatarUrl;
    },

    // Получение аватарки для чата
    getChatAvatar(chat) {
      // Для личных чатов
      if (chat.type === 'direct' && chat.members && chat.members.length > 0) {
        // Находим ID собеседника
        const otherMemberId = chat.members.find(memberId => 
          String(memberId) !== String(this.currentUser.id)
        );
        
        if (otherMemberId && this.userAvatarsCache[otherMemberId]) {
          return this.getAvatarUrl(this.userAvatarsCache[otherMemberId]);
        }
      }
      
      // Для групповых чатов возвращаем null
      return null;
    },

    // Получение аватарки для сообщения
    getMessageAvatar(userId) {
      const userIdStr = String(userId);
      
      // Если это текущий пользователь
      if (userIdStr === String(this.currentUser?.id) && this.userSettings?.avatarUrl) {
        return this.getAvatarUrl(this.userSettings.avatarUrl);
      }
      
      // Проверяем кэш
      if (this.userAvatarsCache[userId]) {
        return this.getAvatarUrl(this.userAvatarsCache[userId]);
      }
      
      // Если нет в кэше, возвращаем null
      return null;
    },

    // Удаление сообщения
    async deleteMessage(message) {
      console.log('Удаление сообщения:', message);
      
      if (!confirm('Удалить это сообщение?')) return;
      
      try {
        const result = await window.go.main.App.DeleteMessage(
          message.id,
          this.currentUser.id
        );
        const response = JSON.parse(result);
        
        console.log('Результат удаления:', response);
        
        if (response.success) {
          this.messages = this.messages.filter(m => m.id !== message.id);
          
          await this.loadUserData();
          
          console.log('✅ Сообщение удалено из интерфейса');
        } else {
          alert('Ошибка удаления: ' + response.error);
        }
      } catch (error) {
        console.error('Ошибка удаления:', error);
        alert('Ошибка удаления сообщения: ' + error.message);
      }
    },

    // Контекстное меню для сообщений
    showMessageContext(message, event) {
      if (String(message.authorId) !== String(this.currentUser.id)) return;
      
      this.selectedMessage = message;
      this.showMessageContextMenu = true;
      this.contextMenuStyle = {
        left: event.clientX + 'px',
        top: event.clientY + 'px'
      };
      
      setTimeout(() => {
        document.addEventListener('click', this.hideMessageContext);
      }, 100);
    },

    hideMessageContext() {
      this.showMessageContextMenu = false;
      this.selectedMessage = null;
      document.removeEventListener('click', this.hideMessageContext);
    },

    // Удаление через контекстное меню
    async deleteMessageContext() {
      if (!this.selectedMessage) return;
      await this.deleteMessage(this.selectedMessage);
      this.hideMessageContext();
    },

    // Контекстное меню для чатов
    showChatContext(chat, event) {
      this.selectedChat = chat;
      this.showChatContextMenu = true;
      this.chatContextMenuStyle = {
        left: event.clientX + 'px',
        top: event.clientY + 'px'
      };
      
      setTimeout(() => {
        document.addEventListener('click', this.hideChatContext);
      }, 100);
    },

    hideChatContext() {
      this.showChatContextMenu = false;
      this.selectedChat = null;
      document.removeEventListener('click', this.hideChatContext);
    },

    // Удаление чата
    async deleteChatContext() {
      if (!this.selectedChat) return;
      
      if (!confirm(`Удалить чат "${this.selectedChat.name}"?`)) return;
      
      try {
        const result = await window.go.main.App.DeleteChat(
          this.selectedChat.id,
          this.currentUser.id
        );
        const response = JSON.parse(result);
        
        if (response.success) {
          await this.loadUserData();
          if (this.activeChat?.id === this.selectedChat.id) {
            this.activeChat = null;
            this.messages = [];
          }
        } else {
          alert('Ошибка удаления: ' + response.error);
        }
      } catch (error) {
        console.error('Ошибка удаления чата:', error);
        alert('Ошибка удаления чата');
      }
      
      this.hideChatContext();
    },

    // Поиск пользователей
    async onSearchUsers() {
      if (this.searchQuery.length < 2) {
        this.searchResults = [];
        return;
      }
      
      try {
        const result = await window.go.main.App.SearchUsers(
          this.searchQuery,
          this.currentUser.id
        );
        this.searchResults = JSON.parse(result);
      } catch (error) {
        console.error('Ошибка поиска:', error);
        this.searchResults = [];
      }
    },
    
    addUserToChat(user) {
      if (!this.selectedUsers.find(u => u.id === user.id)) {
        if (this.newChatType === 'direct' && this.selectedUsers.length >= 1) {
          alert('Для личного чата можно выбрать только одного пользователя');
          return;
        }
        this.selectedUsers.push(user);
      }
      this.searchQuery = '';
      this.searchResults = [];
    },
    
    removeUserFromChat(userId) {
      this.selectedUsers = this.selectedUsers.filter(u => u.id !== userId);
    },
    
    onChatTypeChange() {
      this.selectedUsers = [];
      this.searchQuery = '';
      this.searchResults = [];
    },
    
    async createChat() {
      if (!this.canCreateChat) return;
  
      let chatName = this.newChatName;
      if (this.newChatType === 'direct') {
    // Вместо имени собеседника передаем пустое имя или "Личный чат"
        chatName = "Личный чат"; // или пустую строку ""
        console.log("Для личного чата установлено общее название:", chatName);
      }
  
      const memberIDs = this.selectedUsers.map(user => user.id);
  
      try {
        const result = await window.go.main.App.CreateChat(
          chatName, // Теперь передаем общее название, а не имя пользователя
          this.newChatType,
          memberIDs,
          this.currentUser.id
        );
        const response = JSON.parse(result);
    
        if (response.success) {
          await this.loadUserData();
          this.showCreateChat = false;
          this.resetCreateChatForm();
          this.selectChat(response.chat);
        } else {
          alert('Ошибка создания чата: ' + response.error);
        }
      } catch (error) {
        console.error('Ошибка создания чата:', error);
        alert('Ошибка создания чата');
     }
    },

    cancelCreateChat() {
      this.showCreateChat = false;
      this.resetCreateChatForm();
    },

    resetCreateChatForm() {
      this.newChatName = '';
      this.newChatType = 'direct';
      this.selectedUsers = [];
      this.searchQuery = '';
      this.searchResults = [];
    },
    
    logout() {
      if (this.currentUser) {
        window.go.main.App.Logout(this.currentUser.id);
      }
      this.currentUser = null;
      this.activeChat = null;
      this.messages = [];
      this.chats = [];
      this.userAvatarsCache = {};
      localStorage.removeItem('currentUser');
    },
    
    scrollToBottom() {
      this.$nextTick(() => {
        const container = this.$refs.messagesContainer;
        if (container) {
          container.scrollTop = container.scrollHeight;
        }
      });
    },
    
    formatTime(timestamp) {
      if (!timestamp) return '';
      const date = new Date(timestamp);
      return date.toLocaleTimeString(this.userSettings?.language || 'ru-RU', { 
        hour: '2-digit', 
        minute: '2-digit' 
      });
    },

    // === МЕТОДЫ ДЛЯ НАСТРОЕК ===

    // Открытие настроек
    async openSettings() {
      console.log("🔄 Открытие настроек...");
      
      try {
        const result = await window.go.main.App.GetUserSettings(this.currentUser.id);
        const response = JSON.parse(result);
        
        if (response.success) {
          this.userSettings = response.settings;
          this.showSettings = true;
          
          console.log("✅ Настройки загружены");
        }
      } catch (error) {
        console.error('Ошибка загрузки настроек:', error);
      }
    },
    
    closeSettings() {
      this.showSettings = false;
      this.resetSettingsForm();
    },
    
    resetSettingsForm() {
      this.settingsTab = 'profile';
      this.isEditingUsername = false;
      this.newUsername = '';
      this.usernameError = '';
      this.usernameSuccess = '';
      this.passwordData = {
        oldPassword: '',
        newPassword: '',
        confirmPassword: ''
      };
      this.passwordError = '';
      this.passwordSuccess = '';
    },
    
    // Начало редактирования имени
    startEditingUsername() {
      this.isEditingUsername = true;
      this.newUsername = this.currentUser.username;
      this.usernameError = '';
      this.usernameSuccess = '';
    },
    
    // Отмена редактирования имени
    cancelEditingUsername() {
      this.isEditingUsername = false;
      this.newUsername = '';
      this.usernameError = '';
      this.usernameSuccess = '';
    },
    
    // Обновление имени пользователя
    async updateUsername() {
      if (!this.newUsername.trim() || this.newUsername === this.currentUser.username) return;
      
      // Валидация
      if (this.newUsername.length < 3) {
        this.usernameError = 'Имя пользователя должно содержать не менее 3 символов';
        return;
      }
      
      if (this.newUsername.length > 20) {
        this.usernameError = 'Имя пользователя должно содержать не более 20 символов';
        return;
      }
      
      this.usernameError = '';
      this.usernameSuccess = '';
      
      try {
        const result = await window.go.main.App.UpdateUsername(
          this.currentUser.id,
          this.newUsername
        );
        const response = JSON.parse(result);
        
        if (response.success) {
          this.currentUser.username = response.username;
          localStorage.setItem('currentUser', JSON.stringify(this.currentUser));
          this.usernameSuccess = 'Имя пользователя успешно изменено';
          this.isEditingUsername = false;
          this.newUsername = '';
          
          // Обновляем список чатов
          await this.loadUserData();
          
          // Показываем уведомление
          this.showNotification('Имя пользователя изменено', 'success');
        } else {
          this.usernameError = response.error;
        }
      } catch (error) {
        this.usernameError = 'Ошибка изменения имени';
        console.error('Update username error:', error);
      }
    },
    
    // Сохранение настроек
    async saveSettings() {
      if (!this.userSettings) {
        console.error("userSettings не определен");
        return;
      }
      
      console.log("Сохранение настроек:", this.userSettings);
      
      try {
        const settingsJSON = JSON.stringify(this.userSettings);
        console.log("Отправка JSON:", settingsJSON);
        
        const result = await window.go.main.App.UpdateUserSettings(settingsJSON);
        console.log("Результат от Go:", result);
        
        const response = JSON.parse(result);
        console.log("Парсированный ответ:", response);
        
        if (response.success) {
          console.log("✅ Настройки сохранены");
          this.showNotification('Настройки сохранены', 'success');
          
          // Обновляем кэш для текущего пользователя
          if (this.currentUser && this.userSettings.avatarUrl) {
            this.userAvatarsCache[this.currentUser.id] = this.userSettings.avatarUrl;
          }
          
          // Сохраняем настройки в localStorage для применения после перезагрузки
          localStorage.setItem('userSettings', JSON.stringify(this.userSettings));
          
        } else {
          console.error("❌ Ошибка сохранения настроек:", response.error);
          this.showNotification('Ошибка сохранения: ' + response.error, 'error');
        }
      } catch (error) {
        console.error('Ошибка сохранения настроек:', error);
        this.showNotification('Ошибка сохранения настроек', 'error');
      }
    },
    
    // Смена языка
    changeLanguage() {
      if (!this.userSettings || !this.userSettings.language) return;
      
      console.log("Смена языка на:", this.userSettings.language);
      this.saveSettings();
      
      // Применяем язык к форматам дат
      this.$forceUpdate();
    },
    
    // Загрузка аватарки
    triggerAvatarInput() {
      this.$refs.avatarInput.click();
    },
    
    async handleAvatarSelect(event) {
      const file = event.target.files[0];
      if (!file) return;
      
      if (!file.type.startsWith('image/')) {
        alert('Пожалуйста, выберите изображение');
        return;
      }
      
      if (file.size > 2 * 1024 * 1024) {
        alert('Размер изображения не должен превышать 2MB');
        return;
      }
      
      try {
        console.log("Загрузка аватарки...");
        
        const base64DataUrl = await this.convertFileToDataURL(file);
        console.log("Data URL создан, длина:", base64DataUrl.length);
        
        this.userSettings.avatarUrl = base64DataUrl;
        
        // Обновляем кэш для текущего пользователя
        this.userAvatarsCache[this.currentUser.id] = base64DataUrl;
        
        await this.saveSettings();
        
        console.log("✅ Аватарка сохранена");
        this.showNotification('Аватарка успешно загружена!', 'success');
      } catch (error) {
        console.error('Ошибка загрузки аватарки:', error);
        this.showNotification('Ошибка загрузки аватарки: ' + error.message, 'error');
      }
      
      event.target.value = '';
    },
    
    convertFileToDataURL(file) {
      return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = (e) => {
          resolve(e.target.result);
        };
        reader.onerror = reject;
        reader.readAsDataURL(file);
      });
    },
    
    async removeAvatar() {
      if (!confirm('Удалить аватарку?')) return;
      
      try {
        this.userSettings.avatarUrl = '';
        
        // Обновляем кэш для текущего пользователя
        this.userAvatarsCache[this.currentUser.id] = '';
        
        await this.saveSettings();
        
        console.log("✅ Аватарка удалена");
        this.showNotification('Аватарка удалена', 'success');
      } catch (error) {
        console.error('Ошибка удаления аватарки:', error);
        this.showNotification('Ошибка удаления аватарки', 'error');
      }
    },
    
    // Смена пароля
    async changePassword() {
      if (!this.canChangePassword) return;
      
      this.passwordError = '';
      this.passwordSuccess = '';
      
      if (this.passwordData.newPassword.length < 6) {
        this.passwordError = 'Пароль должен быть не менее 6 символов';
        return;
      }
      
      try {
        const result = await window.go.main.App.ChangePassword(
          this.currentUser.id,
          this.passwordData.oldPassword,
          this.passwordData.newPassword
        );
        const response = JSON.parse(result);
        
        if (response.success) {
          this.passwordSuccess = 'Пароль успешно изменен';
          this.passwordData = {
            oldPassword: '',
            newPassword: '',
            confirmPassword: ''
          };
          this.showNotification('Пароль успешно изменен', 'success');
        } else {
          this.passwordError = response.error;
          this.showNotification('Ошибка: ' + response.error, 'error');
        }
      } catch (error) {
        this.passwordError = 'Ошибка смены пароля';
        console.error('Change password error:', error);
        this.showNotification('Ошибка смены пароля', 'error');
      }
    },
    
    // Удаление аккаунта
    async confirmDeleteAccount() {
      if (!this.deletePassword) return;
      
      if (!confirm('Вы уверены? Это действие нельзя отменить!')) return;
      
      try {
        const result = await window.go.main.App.DeleteAccount(
          this.currentUser.id,
          this.deletePassword
        );
        const response = JSON.parse(result);
        
        if (response.success) {
          alert('Ваш аккаунт был удален');
          this.logout();
        } else {
          this.deleteError = response.error;
          this.showNotification('Ошибка: ' + response.error, 'error');
        }
      } catch (error) {
        this.deleteError = 'Ошибка удаления аккаунта';
        console.error('Delete account error:', error);
        this.showNotification('Ошибка удаления аккаунта', 'error');
      }
      
      this.showDeleteAccount = false;
      this.deletePassword = '';
      this.deleteError = '';
    },

    // Вспомогательные методы
    formatDate(dateString) {
      if (!dateString) return '';
      const date = new Date(dateString);
      return date.toLocaleDateString(this.userSettings?.language || 'ru-RU', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
      });
    },

    toggleDesktopNotifications() {
      if (this.desktopNotifications && Notification.permission !== 'granted') {
        Notification.requestPermission().then(permission => {
          if (permission !== 'granted') {
            this.desktopNotifications = false;
          }
        });
      }
    },

    saveNotificationSettings() {
      localStorage.setItem('notificationPreview', this.notificationPreview);
    },

    exportData() {
      alert('Экспорт данных в разработке');
    },

    logoutAllSessions() {
      if (confirm('Завершить все сессии на других устройствах?')) {
        alert('Все сессии завершены');
      }
    },

    unmuteChat(chatId) {
      this.mutedChats = this.mutedChats.filter(chat => chat.id !== chatId);
    },

    // Метод для уведомлений
    showNotification(message, type = 'info') {
      const notification = document.createElement('div');
      notification.textContent = message;
      notification.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        padding: 10px 20px;
        background: ${type === 'success' ? '#27ae60' : '#e74c3c'};
        color: white;
        border-radius: 5px;
        z-index: 9999;
        box-shadow: 0 2px 10px rgba(0,0,0,0.2);
      `;
      
      document.body.appendChild(notification);
      
      setTimeout(() => {
        notification.remove();
      }, 3000);
    },

    // Обработчики ошибок аватарок
    handleAvatarError(event) {
      console.error("Ошибка загрузки изображения аватарки");
      event.target.style.display = 'none';
      
      const container = event.target.parentElement;
      const placeholder = document.createElement('div');
      placeholder.className = 'avatar-placeholder';
      placeholder.textContent = this.currentUser.username.charAt(0).toUpperCase();
      
      container.innerHTML = '';
      container.appendChild(placeholder);
    },

    handleProfileAvatarError(event) {
      console.log("Ошибка загрузки аватарки профиля");
      event.target.style.display = 'none';
      
      const container = event.target.parentElement;
      const placeholder = container.querySelector('.avatar-placeholder-small');
      if (placeholder) {
        placeholder.style.display = 'flex';
      }
    },

    handleMessageAvatarError(event, userId) {
      console.log("Ошибка загрузки аватарки сообщения:", userId);
      event.target.style.display = 'none';
      
      const container = event.target.parentElement;
      const placeholder = container.querySelector('.avatar-placeholder-small');
      if (placeholder) {
        placeholder.style.display = 'flex';
      }
    },

    handleChatAvatarError(event, chatId) {
      console.log("Ошибка загрузки аватарки чата:", chatId);
      event.target.style.display = 'none';
      
      const container = event.target.parentElement;
      const placeholder = container.querySelector('.avatar-placeholder-small');
      if (placeholder) {
        placeholder.style.display = 'flex';
      }
    },

    // Показать профиль пользователя
    showUserProfile(userId) {
      console.log("Показать профиль пользователя:", userId);
      alert(`Профиль пользователя ID: ${userId}\nФункция в разработке`);
    },

    // Показать информацию о чате
    showChatInfo(chat) {
      console.log("Информация о чате:", chat);
    },

    // app.vue - добавьте этот метод
    getChatDisplayName(chat) {
      // Если чат не личный, возвращаем как есть
      if (chat.type !== 'direct') {
        return chat.name;
      }
  
      // Для личных чатов находим собеседника и показываем его имя
      if (chat.members && chat.members.length > 0) {
        // Находим ID собеседника (не текущего пользователя)
        const otherMemberId = chat.members.find(memberId => 
          String(memberId) !== String(this.currentUser?.id)
        );
    
        if (otherMemberId) {
          // Ищем собеседника в availableUsers
          const otherUser = this.availableUsers.find(u => 
            String(u.id) === String(otherMemberId)
          );
      
          if (otherUser) {
            return otherUser.username;
          }
      
          // Если не нашли в availableUsers, ищем в кэше аватарок
          // (пользователи могут быть загружены при получении аватарок)
          if (this.userAvatarsCache[otherMemberId]) {
            // Можно вернуть placeholder, так как имя не знаем
            return "Пользователь";
          }
        }
      }
  
      // Запасной вариант
      return chat.name || "Личный чат";
    },

    // Смена темы
    changeTheme(theme) {
      if (!this.userSettings) return;
      
      console.log("Смена темы на:", theme);
      
      // Сохраняем новую тему
      this.userSettings.theme = theme;
      
      // Немедленно применяем тему
      this.applyTheme(theme);
      
      // Сохраняем настройки
      this.saveSettings();
    },
    
    // Применение темы
    applyTheme(theme) {
      console.log("Применение темы:", theme);
      
      const root = document.documentElement;
      
      if (theme === 'light') {
        // Светлая тема
        root.style.setProperty('--bg-primary', '#ffffff');
        root.style.setProperty('--bg-secondary', '#f5f5f5');
        root.style.setProperty('--bg-tertiary', '#e9e9e9');
        root.style.setProperty('--text-primary', '#333333');
        root.style.setProperty('--text-secondary', '#666666');
        root.style.setProperty('--text-tertiary', '#999999');
        root.style.setProperty('--border-color', '#e0e0e0');
        root.style.setProperty('--message-bg-own', '#7289da');
        root.style.setProperty('--message-bg-other', '#f0f0f0');
        root.style.setProperty('--message-text-own', '#ffffff');
        root.style.setProperty('--message-text-other', '#333333');
        root.style.setProperty('--input-bg', '#ffffff');
        root.style.setProperty('--input-border', '#ddd');
        root.style.setProperty('--input-text', '#333333');
        
      } else {
        // Темная тема (по умолчанию)
        root.style.setProperty('--bg-primary', '#36393f');
        root.style.setProperty('--bg-secondary', '#2f3136');
        root.style.setProperty('--bg-tertiary', '#40444b');
        root.style.setProperty('--text-primary', '#ffffff');
        root.style.setProperty('--text-secondary', '#b9bbbe');
        root.style.setProperty('--text-tertiary', '#72767d');
        root.style.setProperty('--border-color', '#40444b');
        root.style.setProperty('--message-bg-own', '#7289da');
        root.style.setProperty('--message-bg-other', '#40444b');
        root.style.setProperty('--message-text-own', '#ffffff');
        root.style.setProperty('--message-text-other', '#ffffff');
        root.style.setProperty('--input-bg', '#40444b');
        root.style.setProperty('--input-border', 'transparent');
        root.style.setProperty('--input-text', '#ffffff');
      }
    },
    
    // Применение размера шрифта
    applyFontSize(size) {
      console.log("Применение размера шрифта:", size);
      
      const root = document.documentElement;
      root.style.setProperty('--base-font-size', size + 'px');
    },
    
    // Смена плотности интерфейса
    changeDensity(density) {
      if (!this.userSettings) return;
      
      console.log("Смена плотности на:", density);
      
      // Сохраняем новую плотность
      this.userSettings.density = density;
      
      // Сохраняем настройки
      this.saveSettings();
    },

    // Метод для применения плотности
    applyDensity(density) {
      console.log("Применение плотности:", density);
      
      // Плотность применяется через CSS классы
    }
  },
  

  
  async mounted() {
    const savedUser = localStorage.getItem('currentUser');
    if (savedUser) {
      this.currentUser = JSON.parse(savedUser);
      
      // Параллельно загружаем чаты и настройки
      await Promise.all([
        this.loadUserData(),
        this.loadUserSettings()
      ]);
    }
  }
}
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

.app {
  height: 100vh;
  font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
  overflow: hidden;
  font-size: var(--base-font-size, 14px);
}

/* Переменные для темы */
:root {
  /* Темная тема (по умолчанию) */
  --bg-primary: #36393f;
  --bg-secondary: #2f3136;
  --bg-tertiary: #40444b;
  --text-primary: #ffffff;
  --text-secondary: #b9bbbe;
  --text-tertiary: #72767d;
  --border-color: #40444b;
  --message-bg-own: #7289da;
  --message-bg-other: #40444b;
  --message-text-own: #ffffff;
  --message-text-other: #ffffff;
  --input-bg: #40444b;
  --input-border: transparent;
  --input-text: #ffffff;
  --base-font-size: 14px;
}

/* Стили для светлой темы */
.app.theme-light {
  --bg-primary: #ffffff;
  --bg-secondary: #f5f5f5;
  --bg-tertiary: #e9e9e9;
  --text-primary: #333333;
  --text-secondary: #666666;
  --text-tertiary: #999999;
  --border-color: #e0e0e0;
  --message-bg-own: #7289da;
  --message-bg-other: #f0f0f0;
  --message-text-own: #ffffff;
  --message-text-other: #333333;
  --input-bg: #ffffff;
  --input-border: #ddd;
  --input-text: #333333;
}

/* Стили для плотности */
.density-compact .chat-item {
  padding: 0.5rem !important;
  min-height: 50px !important;
}

.density-compact .message-avatar,
.density-compact .chat-avatar {
  width: 32px !important;
  height: 32px !important;
  margin: 0 0.75rem !important;
}

.density-compact .message {
  margin-bottom: 0.5rem !important;
}

.density-compact .message-text,
.density-compact .file-message {
  padding: 0.25rem 0.75rem !important;
}

.density-spacious .chat-item {
  padding: 1.5rem !important;
  min-height: 90px !important;
}

.density-spacious .message-avatar,
.density-spacious .chat-avatar {
  width: 48px !important;
  height: 48px !important;
  margin: 0 1.25rem !important;
}

.density-spacious .message {
  margin-bottom: 1.5rem !important;
}

.density-spacious .message-text,
.density-spacious .file-message {
  padding: 0.75rem 1.25rem !important;
}

/* Стили для изменения имени пользователя */
.username-view {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  background: #f8f9fa;
  border-radius: 5px;
  border: 1px solid #ddd;
}

.current-username-display {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.current-username-label {
  font-size: 0.9rem;
  color: #666;
}

.current-username-value {
  font-size: 1.2rem;
  font-weight: bold;
  color: #333;
}

.username-edit {
  animation: slideDown 0.3s ease;
}

@keyframes slideDown {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.username-edit-actions {
  display: flex;
  gap: 0.5rem;
}

.username-hint {
  font-size: 0.8rem;
  color: #666;
  margin-top: 0.5rem;
  padding-left: 0.5rem;
}

/* Стили авторизации */
.auth-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.auth-form {
  background: white;
  padding: 2rem;
  border-radius: 10px;
  box-shadow: 0 10px 25px rgba(0,0,0,0.2);
  width: 400px;
}

.auth-form h2 {
  text-align: center;
  margin-bottom: 1.5rem;
  color: #333;
}

.tabs {
  display: flex;
  margin-bottom: 1.5rem;
  border-bottom: 1px solid #ddd;
}

.tab {
  flex: 1;
  padding: 0.75rem;
  background: none;
  border: none;
  cursor: pointer;
  border-bottom: 2px solid transparent;
}

.tab.active {
  border-bottom-color: #667eea;
  color: #667eea;
}

.auth-form input {
  width: 100%;
  padding: 0.75rem;
  margin-bottom: 1rem;
  border: 1px solid #ddd;
  border-radius: 5px;
  font-size: 1rem;
}

.btn-primary {
  width: 100%;
  padding: 0.75rem;
  background: #667eea;
  color: white;
  border: none;
  border-radius: 5px;
  font-size: 1rem;
  cursor: pointer;
}

.btn-primary:hover:not(:disabled) {
  background: #5a6fd8;
}

.btn-primary:disabled {
  background-color: #95a5a6;
  cursor: not-allowed;
}

.error-message {
  color: #e74c3c;
  text-align: center;
  margin-top: 1rem;
}

.demo-credentials {
  margin-top: 1rem;
  padding: 1rem;
  background: #f8f9fa;
  border-radius: 5px;
  text-align: center;
  font-size: 0.9rem;
  color: #666;
}

/* Стили мессенджера */
.messenger {
  display: flex;
  height: 100vh;
  background-color: var(--bg-primary);
  color: var(--text-primary);
  overflow: hidden;
}

.sidebar {
  width: 300px;
  background-color: var(--bg-secondary);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-right: 1px solid var(--border-color);
}

.sidebar-header {
  padding: 1rem;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-shrink: 0;
}

.sidebar-header h3 {
  color: var(--text-primary);
}

.btn-icon {
  background: #7289da;
  color: white;
  border: none;
  border-radius: 50%;
  width: 30px;
  height: 30px;
  cursor: pointer;
  font-size: 1.2rem;
}

.chats-list {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
}

.chat-item {
  display: flex;
  padding: 1rem;
  cursor: pointer;
  border-bottom: 1px solid var(--border-color);
  color: var(--text-primary);
  flex-shrink: 0;
  min-height: 70px;
  transition: all 0.2s ease;
}

.chat-item:hover {
  background-color: var(--bg-tertiary);
}

.chat-item.active {
  background: #7289da;
  color: white;
}

.chat-item.active .chat-name,
.chat-item.active .last-message,
.chat-item.active .chat-meta {
  color: white;
}

.chat-avatar {
  width: 40px;
  height: 40px;
  margin-right: 1rem;
  flex-shrink: 0;
  cursor: pointer;
  transition: all 0.2s ease;
}

.chat-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.chat-name {
  font-weight: bold;
  margin-bottom: 0.25rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--text-primary);
}

.last-message {
  font-size: 0.8rem;
  color: var(--text-secondary);
  display: flex;
  align-items: center;
  min-width: 0;
}

.last-message-author {
  font-weight: 500;
  margin-right: 4px;
  flex-shrink: 0;
  white-space: nowrap;
}

.last-message-text {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  flex: 1;
  min-width: 0;
}

.chat-meta {
  font-size: 0.8rem;
  color: var(--text-tertiary);
  font-style: italic;
}

.user-profile {
  padding: 1rem;
  border-top: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
  color: var(--text-primary);
  flex-shrink: 0;
}

.user-info-with-avatar {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex: 1;
}

.user-avatar-small {
  width: 36px;
  height: 36px;
  cursor: pointer;
  transition: transform 0.2s;
}

.user-avatar-small:hover {
  transform: scale(1.1);
}

.user-info {
  flex: 1;
}

.user-status {
  font-size: 0.8rem;
  color: #43b581;
  display: block;
}

.user-actions {
  display: flex;
  gap: 0.5rem;
}

.btn-logout {
  background: none;
  border: none;
  color: var(--text-primary);
  cursor: pointer;
  font-size: 1.2rem;
}

/* Область чата */
.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  background-color: var(--bg-primary);
  overflow: hidden;
}

.chat-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  height: 100%;
}

.chat-header {
  padding: 1rem;
  border-bottom: 1px solid var(--border-color);
  color: var(--text-primary);
  flex-shrink: 0;
}

.chat-members {
  font-size: 0.9rem;
  color: var(--text-secondary);
}

/* Обертка для сообщений с фиксированной высотой */
.messages-wrapper {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.messages-container {
  flex: 1;
  padding: 1rem;
  overflow-y: auto;
  overflow-x: hidden;
  min-height: 0;
}

/* Стили для сообщений */
.message {
  display: flex;
  margin-bottom: 1rem;
  color: var(--text-primary);
  flex-shrink: 0;
  transition: all 0.2s ease;
}

.message.own {
  flex-direction: row-reverse;
}

.message-avatar {
  width: 40px;
  height: 40px;
  margin: 0 1rem;
  flex-shrink: 0;
  cursor: pointer;
  transition: all 0.2s ease;
}

.message-avatar:hover {
  transform: scale(1.1);
}

.message-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  max-width: 70%;
  min-width: 0;
}

.message-header {
  display: flex;
  align-items: center;
  margin-bottom: 0.25rem;
  flex-shrink: 0;
}

.message.own .message-header {
  flex-direction: row-reverse;
}

.message-author {
  font-weight: bold;
  margin-right: 0.5rem;
  white-space: nowrap;
  color: var(--text-primary);
}

.message.own .message-author {
  margin-right: 0;
  margin-left: 0.5rem;
  color: var(--message-text-own);
}

.message-time {
  font-size: 0.8rem;
  color: var(--text-tertiary);
  white-space: nowrap;
}

.message-text {
  background: var(--message-bg-other);
  padding: 0.5rem 1rem;
  border-radius: 10px;
  word-wrap: break-word;
  position: relative;
  cursor: pointer;
  min-width: 0;
  word-break: break-word;
  overflow-wrap: break-word;
  color: var(--message-text-other);
}

.message.own .message-text {
  background: var(--message-bg-own);
  color: var(--message-text-own);
}

/* Стили для файловых сообщений */
.file-message {
  background: var(--message-bg-other);
  padding: 1rem;
  border-radius: 10px;
  position: relative;
  cursor: pointer;
  max-width: 400px;
  min-width: 250px;
  color: var(--message-text-other);
}

.message.own .file-message {
  background: var(--message-bg-own);
  color: var(--message-text-own);
}

.file-info {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.file-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.file-details {
  flex: 1;
  min-width: 0;
}

.file-name {
  font-weight: 500;
  margin-bottom: 0.25rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.file-size {
  font-size: 0.8rem;
  opacity: 0.8;
}

.file-download-btn {
  background: none;
  border: none;
  font-size: 1.2rem;
  cursor: pointer;
  padding: 0.25rem;
  border-radius: 4px;
  transition: background-color 0.2s;
  flex-shrink: 0;
}

.file-download-btn:hover {
  background: rgba(255, 255, 255, 0.1);
}

.file-caption {
  margin-top: 0.5rem;
  padding-top: 0.5rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
  font-style: italic;
}

.message.own .file-caption {
  border-top-color: rgba(255, 255, 255, 0.2);
}

/* Кнопки действий для сообщений */
.message-delete-btn {
  position: absolute;
  top: -8px;
  right: -8px;
  background: #e74c3c;
  color: white;
  border: none;
  border-radius: 50%;
  width: 24px;
  height: 24px;
  cursor: pointer;
  font-size: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.2s, background-color 0.2s;
  z-index: 10;
}

.message-delete-btn:hover {
  background: #c0392b;
}

.message.own .message-text:hover .message-delete-btn,
.file-message:hover .message-delete-btn {
  opacity: 1;
}

/* Адаптация кнопки удаления для файловых сообщений */
.file-message .message-delete-btn {
  top: -6px;
  right: -6px;
}

/* Стили для поля ввода с файлами */
.input-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
  flex-wrap: wrap;
}

.file-attach-btn {
  background: none;
  border: none;
  font-size: 1.2rem;
  cursor: pointer;
  padding: 0.5rem;
  border-radius: 4px;
  transition: background-color 0.2s;
  color: var(--text-primary);
}

.file-attach-btn:hover {
  background: var(--bg-tertiary);
}

.selected-files {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.selected-file {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  background: #7289da;
  color: white;
  padding: 0.25rem 0.5rem;
  border-radius: 15px;
  font-size: 0.8rem;
}

.remove-file {
  background: none;
  border: none;
  color: white;
  cursor: pointer;
  font-size: 1rem;
  padding: 0;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.remove-file:hover {
  background: rgba(255, 255, 255, 0.2);
}

.message-input-container {
  padding: 1rem;
  border-top: 1px solid var(--border-color);
  display: flex;
  gap: 1rem;
  flex-shrink: 0;
}

.message-input {
  flex: 1;
  padding: 0.75rem;
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: 5px;
  color: var(--input-text);
  font-size: 1rem;
}

.send-button {
  padding: 0.75rem 1.5rem;
  background: #7289da;
  color: white;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  flex-shrink: 0;
}

.no-chat-selected {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: var(--text-tertiary);
}

/* Модальное окно */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal {
  background: white;
  padding: 2rem;
  border-radius: 10px;
  width: 500px;
  max-width: 90vw;
  max-height: 90vh;
  overflow-y: auto;
}

.modal h3 {
  margin-bottom: 1.5rem;
  text-align: center;
}

/* Стили для формы */
.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: bold;
  color: #333;
}

.modal-input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 5px;
  font-size: 1rem;
}

.input-error {
  border-color: #e74c3c !important;
  background-color: #fdf2f2;
}

.error-text {
  color: #e74c3c;
  font-size: 0.8rem;
  margin-top: 0.25rem;
}

.success-text {
  color: #27ae60;
  font-size: 0.8rem;
  margin-top: 0.25rem;
}

/* Стили для поиска */
.search-input {
  margin-bottom: 0.5rem;
}

.search-results {
  border: 1px solid #ddd;
  border-radius: 5px;
  max-height: 200px;
  overflow-y: auto;
  background: white;
}

.search-result-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem;
  border-bottom: 1px solid #eee;
  cursor: pointer;
  transition: background-color 0.2s;
  color: #333;
}

.search-result-item:hover {
  background-color: #f5f5f5;
}

.search-result-item:last-child {
  border-bottom: none;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.username {
  color: #333;
  font-weight: 500;
}

.add-button {
  color: #667eea;
  font-weight: bold;
  font-size: 1.2rem;
}

.selected-users {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.5rem;
}

.selected-user {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  background: #667eea;
  color: white;
  padding: 0.25rem 0.5rem;
  border-radius: 15px;
  font-size: 0.9rem;
}

.remove-user {
  background: none;
  border: none;
  color: white;
  cursor: pointer;
  font-size: 1.2rem;
  padding: 0;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.remove-user:hover {
  background: rgba(255, 255, 255, 0.2);
}

.modal-actions {
  display: flex;
  gap: 1rem;
  justify-content: flex-end;
}

.btn-secondary {
  padding: 0.5rem 1rem;
  background: #747f8d;
  color: white;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  white-space: nowrap;
}

.btn-secondary:hover {
  background: #5a6573;
}

/* Контекстное меню */
.context-menu {
  position: fixed;
  background: white;
  border: 1px solid #ddd;
  border-radius: 5px;
  box-shadow: 0 2px 10px rgba(0,0,0,0.1);
  z-index: 1000;
  min-width: 200px;
}

.context-item {
  padding: 0.75rem 1rem;
  cursor: pointer;
  border-bottom: 1px solid #eee;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #333;
  font-weight: 500;
}

.context-item:hover {
  background-color: #f5f5f5;
}

.context-item:last-child {
  border-bottom: none;
}

.context-item.delete:hover {
  background-color: #fee;
  color: #e74c3c;
}

.context-item.cancel:hover {
  background-color: #f5f5f5;
}

.status {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.status.online {
  background: #43b581;
}

.status.offline {
  background: #747f8d;
}

/* === СТИЛИ ДЛЯ НАСТРОЕК === */

.settings-modal {
  width: 700px;
  max-height: 80vh;
}

.settings-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.settings-header h3 {
  margin: 0;
}

.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #666;
}

.close-btn:hover {
  color: #333;
}

.settings-tabs {
  display: flex;
  border-bottom: 1px solid #ddd;
  margin-bottom: 1.5rem;
}

.settings-tab {
  flex: 1;
  padding: 0.75rem;
  background: none;
  border: none;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  font-size: 0.9rem;
}

.settings-tab.active {
  border-bottom-color: #667eea;
  color: #667eea;
}

.settings-content {
  min-height: 300px;
}

.tab-content {
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

/* Аватарка */
.avatar-section {
  display: flex;
  align-items: center;
  gap: 2rem;
  margin-bottom: 2rem;
}

.avatar-preview {
  width: 100px;
  height: 100px;
}

.avatar-image {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  overflow: hidden;
  border: 3px solid #667eea;
}

.avatar-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-placeholder {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  background: #667eea;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 2rem;
  color: white;
  font-weight: bold;
  border: 3px solid #667eea;
}

.avatar-actions {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.btn-danger {
  padding: 0.5rem 1rem;
  background: #e74c3c;
  color: white;
  border: none;
  border-radius: 5px;
  cursor: pointer;
}

.btn-danger:hover {
  background: #c0392b;
}

/* Информация о пользователе */
.user-info-display {
  background: #f8f9fa;
  padding: 1rem;
  border-radius: 5px;
  margin-top: 1rem;
}

.info-item {
  display: flex;
  margin-bottom: 0.5rem;
}

.info-item:last-child {
  margin-bottom: 0;
}

.info-label {
  font-weight: bold;
  min-width: 150px;
  color: #333;
}

.info-value {
  color: #666;
}

.info-value.online {
  color: #43b581;
  font-weight: 500;
}

.input-with-button {
  display: flex;
  gap: 0.5rem;
}

.input-with-button .modal-input {
  flex: 1;
}

/* Выбор темы */
.theme-selector {
  display: flex;
  gap: 1rem;
  margin-top: 0.5rem;
}

.theme-option {
  cursor: pointer;
  text-align: center;
}

.theme-option.active .theme-preview {
  border-color: #667eea;
  box-shadow: 0 0 0 2px rgba(102, 126, 234, 0.3);
}

.theme-option.active .theme-name {
  color: #667eea;
  font-weight: bold;
}

.theme-preview {
  width: 100px;
  height: 80px;
  border: 2px solid #ddd;
  border-radius: 8px;
  overflow: hidden;
  margin-bottom: 0.5rem;
  transition: all 0.2s ease;
}

.theme-preview.dark {
  background: #36393f;
}

.theme-preview.light {
  background: #ffffff;
  border-color: #ccc;
}

.theme-demo {
  width: 100%;
  height: 100%;
  position: relative;
}

.demo-header {
  height: 15px;
  background: rgba(255, 255, 255, 0.1);
  margin: 5px;
  border-radius: 3px;
}

.theme-preview.light .demo-header {
  background: rgba(0, 0, 0, 0.1);
}

.demo-sidebar {
  position: absolute;
  left: 5px;
  top: 25px;
  width: 30px;
  height: 45px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 3px;
}

.theme-preview.light .demo-sidebar {
  background: rgba(0, 0, 0, 0.1);
}

.demo-chat {
  position: absolute;
  right: 5px;
  top: 25px;
  width: 55px;
  height: 45px;
  background: rgba(255, 255, 255, 0.15);
  border-radius: 3px;
}

.theme-preview.light .demo-chat {
  background: rgba(0, 0, 0, 0.08);
}

.theme-name {
  font-size: 0.9rem;
  color: #666;
}

/* Плотность интерфейса */
.density-selector {
  display: flex;
  gap: 0.5rem;
}

.density-btn {
  flex: 1;
  padding: 0.75rem;
  background: #f8f9fa;
  border: 1px solid #ddd;
  border-radius: 5px;
  cursor: pointer;
  transition: all 0.2s;
}

.density-btn:hover {
  border-color: #667eea;
}

.density-btn.active {
  background: #667eea;
  color: white;
  border-color: #667eea;
}

/* Размер шрифта */
.range-input {
  width: 100%;
  margin: 0.5rem 0;
}

.font-size-preview {
  margin-top: 0.5rem;
  padding: 0.5rem;
  background: #f8f9fa;
  border-radius: 5px;
  border: 1px solid #ddd;
  transition: font-size 0.2s ease;
}

/* Чекбоксы */
.checkbox-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
  margin-bottom: 0.25rem;
}

.checkbox-label input[type="checkbox"] {
  width: 18px;
  height: 18px;
}

.help-text {
  font-size: 0.8rem;
  color: #666;
  margin-left: 1.5rem;
}

/* Заглушенные чаты */
.muted-chats {
  max-height: 150px;
  overflow-y: auto;
  border: 1px solid #ddd;
  border-radius: 5px;
  padding: 0.5rem;
}

.muted-chat {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.5rem;
  background: #f8f9fa;
  border-radius: 3px;
  margin-bottom: 0.25rem;
}

.muted-chat:last-child {
  margin-bottom: 0;
}

.unmute-btn {
  background: none;
  border: none;
  cursor: pointer;
  font-size: 1rem;
}

.no-muted {
  text-align: center;
  color: #666;
  font-style: italic;
  padding: 1rem;
}

/* Опасная зона */
.danger-zone {
  background: #fdf2f2;
  padding: 1rem;
  border-radius: 5px;
  border: 1px solid #fadbd8;
}

.danger-zone h4 {
  color: #e74c3c;
  margin-bottom: 1rem;
}

.danger-actions {
  display: flex;
  gap: 1rem;
}

/* Сессии */
.session-info {
  margin-top: 2rem;
}

.session {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  background: #f8f9fa;
  border-radius: 5px;
  margin-top: 0.5rem;
}

.session-details {
  flex: 1;
}

.session-meta {
  display: flex;
  gap: 1rem;
  margin-top: 0.25rem;
}

.session-browser {
  font-size: 0.9rem;
  color: #666;
}

.session-time {
  font-size: 0.9rem;
  color: #43b581;
}

/* Удаление аккаунта */
.delete-modal {
  width: 500px;
}

.warning-message {
  background: #fdf2f2;
  padding: 1rem;
  border-radius: 5px;
  margin-bottom: 1rem;
  color: #e74c3c;
}

.warning-message ul {
  margin-left: 1.5rem;
  margin-top: 0.5rem;
}

.warning-message li {
  margin-bottom: 0.25rem;
}

/* Стили для аватарок */
.avatar-image-small {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  overflow: hidden;
  background: #7289da;
}

.avatar-placeholder-small {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  background: #7289da;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-weight: bold;
  font-size: 1.2rem;
}
</style>