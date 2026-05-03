CREATE TABLE IF NOT EXISTS knowledge_documents (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  document_no VARCHAR(64) NOT NULL,
  title VARCHAR(255) NOT NULL,
  source_type VARCHAR(32) NOT NULL,
  week INT NULL,
  topic VARCHAR(64) NULL,
  tags_json JSON NOT NULL,
  origin_path VARCHAR(512) NULL,
  content_hash VARCHAR(64) NOT NULL,
  status VARCHAR(16) NOT NULL,
  chunk_count INT NOT NULL DEFAULT 0,
  created_by BIGINT UNSIGNED NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_document_no (document_no),
  UNIQUE KEY uk_content_hash (content_hash),
  KEY idx_week (week),
  KEY idx_status (status)
);

CREATE TABLE IF NOT EXISTS knowledge_document_contents (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  document_id BIGINT UNSIGNED NOT NULL,
  raw_content LONGTEXT NOT NULL,
  cleaned_content LONGTEXT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_document_id (document_id),
  CONSTRAINT fk_knowledge_document_contents_document
    FOREIGN KEY (document_id) REFERENCES knowledge_documents(id)
    ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS knowledge_chunks (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  chunk_no VARCHAR(64) NOT NULL,
  document_id BIGINT UNSIGNED NOT NULL,
  chunk_index INT NOT NULL,
  title_path VARCHAR(512) NULL,
  content TEXT NOT NULL,
  token_count INT NOT NULL DEFAULT 0,
  metadata_json JSON NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_chunk_no (chunk_no),
  KEY idx_document_chunk_index (document_id, chunk_index),
  CONSTRAINT fk_knowledge_chunks_document
    FOREIGN KEY (document_id) REFERENCES knowledge_documents(id)
    ON DELETE CASCADE
);
