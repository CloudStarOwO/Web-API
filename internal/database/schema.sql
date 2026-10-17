-- ============================================================
-- Varxs 核心数据表结构定义 (schema.sql)
-- 由 Varxs Web 安装向导或迁移工具自动执行
-- ============================================================

-- 1. 用户核心表 (users)
CREATE TABLE IF NOT EXISTS `users` (
  `id` varchar(255) NOT NULL,
  `uid` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) DEFAULT NULL,
  `email` varchar(255) NOT NULL,
  `emailVerified` datetime(3) DEFAULT NULL,
  `image` varchar(255) DEFAULT NULL,
  `password` varchar(255) DEFAULT NULL,
  `role` varchar(32) NOT NULL DEFAULT 'user',
  `banned` tinyint(1) NOT NULL DEFAULT '0',
  `ban_reason` text DEFAULT NULL,
  `ban_expires` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `users_uid_unique` (`uid`),
  UNIQUE KEY `users_email_unique` (`email`)
) ENGINE=InnoDB AUTO_INCREMENT=10001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. 第三方 OAuth 绑定表 (accounts)
CREATE TABLE IF NOT EXISTS `accounts` (
  `userId` varchar(255) NOT NULL,
  `type` varchar(255) NOT NULL,
  `provider` varchar(255) NOT NULL,
  `providerAccountId` varchar(255) NOT NULL,
  `refresh_token` text,
  `access_token` text,
  `expires_at` int DEFAULT NULL,
  `token_type` varchar(255) DEFAULT NULL,
  `scope` varchar(255) DEFAULT NULL,
  `id_token` text,
  `session_state` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`provider`, `providerAccountId`),
  KEY `accounts_userId_idx` (`userId`),
  CONSTRAINT `accounts_userId_users_id_fk` FOREIGN KEY (`userId`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. 数据库会话表 (sessions)
CREATE TABLE IF NOT EXISTS `sessions` (
  `sessionToken` varchar(255) NOT NULL,
  `userId` varchar(255) NOT NULL,
  `expires` datetime(3) NOT NULL,
  PRIMARY KEY (`sessionToken`),
  KEY `sessions_userId_idx` (`userId`),
  KEY `sessions_expires_idx` (`expires`),
  CONSTRAINT `sessions_userId_users_id_fk` FOREIGN KEY (`userId`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. 验证码表 (verificationTokens)
CREATE TABLE IF NOT EXISTS `verificationTokens` (
  `identifier` varchar(255) NOT NULL,
  `token` varchar(255) NOT NULL,
  `expires` datetime(3) NOT NULL,
  PRIMARY KEY (`identifier`, `token`),
  KEY `verificationTokens_identifier_token_idx` (`identifier`, `token`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. 密码重置表 (passwordResets)
CREATE TABLE IF NOT EXISTS `passwordResets` (
  `id` varchar(255) NOT NULL,
  `email` varchar(255) NOT NULL,
  `token_hash` varchar(64) NOT NULL,
  `expires_at` datetime(3) NOT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `password_resets_token_hash_idx` (`token_hash`),
  KEY `password_resets_email_idx` (`email`),
  KEY `password_resets_expires_at_idx` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. 请求限流表 (rateLimits)
CREATE TABLE IF NOT EXISTS `rateLimits` (
  `ip` varchar(64) NOT NULL,
  `action` varchar(64) NOT NULL,
  `attempts` int NOT NULL DEFAULT 0,
  `locked_until` datetime(3) DEFAULT NULL,
  `last_attempt_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`ip`, `action`),
  KEY `rate_limits_locked_until_idx` (`locked_until`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 7. API 密钥表 (apiKeys)
CREATE TABLE IF NOT EXISTS `apiKeys` (
  `id` varchar(255) NOT NULL,
  `userId` varchar(255) NOT NULL,
  `name` varchar(255) NOT NULL DEFAULT 'Default Key',
  `key_prefix` varchar(32) NOT NULL,
  `key_hash` varchar(64) NOT NULL,
  `last_used_at` datetime(3) DEFAULT NULL,
  `expires_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `api_keys_userId_idx` (`userId`),
  KEY `api_keys_key_hash_idx` (`key_hash`),
  CONSTRAINT `api_keys_userId_users_id_fk` FOREIGN KEY (`userId`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 8. WebAuthn Passkey 凭据表 (authenticators)
CREATE TABLE IF NOT EXISTS `authenticators` (
  `credentialID` varchar(255) NOT NULL,
  `userId` varchar(255) NOT NULL,
  `providerAccountId` varchar(255) NOT NULL,
  `credentialPublicKey` text NOT NULL,
  `counter` int NOT NULL DEFAULT 0,
  `credentialDeviceType` varchar(255) NOT NULL,
  `credentialBackedUp` tinyint(1) NOT NULL DEFAULT '0',
  `transports` varchar(255) DEFAULT NULL,
  `name` varchar(255) NOT NULL DEFAULT 'Passkey',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`userId`, `credentialID`),
  UNIQUE KEY `authenticators_credentialID_unique` (`credentialID`),
  KEY `authenticators_userId_idx` (`userId`),
  CONSTRAINT `authenticators_userId_users_id_fk` FOREIGN KEY (`userId`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 9. 工单支持主表 (tickets)
CREATE TABLE IF NOT EXISTS `tickets` (
  `id` varchar(255) NOT NULL,
  `userId` varchar(255) NOT NULL,
  `title` varchar(255) NOT NULL,
  `description` text NOT NULL,
  `category` varchar(64) NOT NULL DEFAULT 'other',
  `priority` varchar(32) NOT NULL DEFAULT 'medium',
  `status` varchar(32) NOT NULL DEFAULT 'open',
  `internal_note` text NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `closed_at` datetime(3) NULL,
  PRIMARY KEY (`id`),
  KEY `tickets_userId_idx` (`userId`),
  KEY `tickets_status_idx` (`status`),
  KEY `tickets_priority_idx` (`priority`),
  KEY `tickets_category_idx` (`category`),
  KEY `tickets_created_at_idx` (`created_at`),
  CONSTRAINT `tickets_userId_users_id_fk` FOREIGN KEY (`userId`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 10. 工单回复沟通表 (ticket_replies)
CREATE TABLE IF NOT EXISTS `ticket_replies` (
  `id` varchar(255) NOT NULL,
  `ticketId` varchar(255) NOT NULL,
  `userId` varchar(255) NOT NULL,
  `content` text NOT NULL,
  `is_staff` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `ticket_replies_ticketId_idx` (`ticketId`),
  KEY `ticket_replies_userId_idx` (`userId`),
  KEY `ticket_replies_created_at_idx` (`created_at`),
  CONSTRAINT `ticket_replies_ticketId_tickets_id_fk` FOREIGN KEY (`ticketId`) REFERENCES `tickets` (`id`) ON DELETE CASCADE,
  CONSTRAINT `ticket_replies_userId_users_id_fk` FOREIGN KEY (`userId`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
