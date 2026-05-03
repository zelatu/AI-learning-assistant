INSERT INTO users (
  username,
  password_hash,
  nickname,
  avatar_url,
  status,
  last_login_at,
  last_login_ip,
  created_at,
  updated_at,
  deleted_at
) VALUES (
  'demo',
  '$2a$10$5Bplw0FXBlZ7ch1J/SGgGOc7SjRwtIGjfKJn5ipIyFlI9X0bofyV6',
  'Demo Learner',
  NULL,
  1,
  NULL,
  NULL,
  '2026-05-03 00:00:00',
  '2026-05-03 00:00:00',
  NULL
)
ON DUPLICATE KEY UPDATE
  id = LAST_INSERT_ID(id),
  password_hash = VALUES(password_hash),
  nickname = VALUES(nickname),
  avatar_url = VALUES(avatar_url),
  status = VALUES(status),
  last_login_at = VALUES(last_login_at),
  last_login_ip = VALUES(last_login_ip),
  updated_at = VALUES(updated_at),
  deleted_at = VALUES(deleted_at);

INSERT INTO user_profiles (
  user_id,
  current_stage,
  target,
  strengths_json,
  weak_topics_json,
  preferences_json,
  created_at,
  updated_at
) VALUES (
  LAST_INSERT_ID(),
  'final-project-prep',
  'Ship a confident final project demo with clear system design.',
  JSON_ARRAY('Go', 'React'),
  JSON_ARRAY('grpc', 'microservice'),
  JSON_OBJECT('language', 'zh-CN', 'pace', 'structured'),
  '2026-05-03 00:00:00',
  '2026-05-03 00:00:00'
)
ON DUPLICATE KEY UPDATE
  current_stage = VALUES(current_stage),
  target = VALUES(target),
  strengths_json = VALUES(strengths_json),
  weak_topics_json = VALUES(weak_topics_json),
  preferences_json = VALUES(preferences_json),
  updated_at = VALUES(updated_at);
