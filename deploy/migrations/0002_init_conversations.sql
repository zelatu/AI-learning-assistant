CREATE TABLE IF NOT EXISTS conversations (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  conversation_no VARCHAR(64) NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  title VARCHAR(128) NULL,
  mode VARCHAR(16) NOT NULL,
  status VARCHAR(16) NOT NULL,
  last_message_at DATETIME NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE KEY uk_conversation_no (conversation_no),
  KEY idx_user_last_message_at (user_id, last_message_at),
  CONSTRAINT fk_conversations_user_id
    FOREIGN KEY (user_id) REFERENCES users (id)
    ON DELETE CASCADE
    ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS messages (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  conversation_id BIGINT UNSIGNED NOT NULL,
  message_no VARCHAR(64) NOT NULL,
  role VARCHAR(16) NOT NULL,
  mode VARCHAR(16) NOT NULL,
  content LONGTEXT NOT NULL,
  citations_json JSON NULL,
  tool_steps_json JSON NULL,
  token_usage_json JSON NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_message_no (message_no),
  KEY idx_conversation_created_at (conversation_id, created_at),
  CONSTRAINT fk_messages_conversation_id
    FOREIGN KEY (conversation_id) REFERENCES conversations (id)
    ON DELETE CASCADE
    ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
