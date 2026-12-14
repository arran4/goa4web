CREATE TABLE `blogs` (
  `idblogs` int(10) NOT NULL AUTO_INCREMENT,
  `forumthread_id` int(10) DEFAULT NULL,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `language_id` int(10) DEFAULT NULL,
  `blog` longtext DEFAULT NULL,
  `written` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `timezone` tinytext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `last_index` datetime DEFAULT NULL,
  PRIMARY KEY (`idblogs`),
  KEY `blogs_FKIndex1` (`language_id`),
  KEY `blogs_FKIndex2` (`users_idusers`),
  KEY `blogs_FKIndex3` (`forumthread_id`)
);

CREATE TABLE `blogs_search` (
  `blog_id` int(10) NOT NULL DEFAULT 0,
  `searchwordlist_idsearchwordlist` int(10) NOT NULL DEFAULT 0,
  `word_count` int(10) NOT NULL DEFAULT 1,
  PRIMARY KEY (`blog_id`,`searchwordlist_idsearchwordlist`),
  KEY `blogs_has_searchwordlist_FKIndex1` (`blog_id`),
  KEY `blogs_has_searchwordlist_FKIndex2` (`searchwordlist_idsearchwordlist`)
);

CREATE TABLE `bookmarks` (
  `idbookmarks` int(10) NOT NULL AUTO_INCREMENT,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `list` mediumblob DEFAULT NULL,
  PRIMARY KEY (`idbookmarks`),
  KEY `bookmarks_FKIndex1` (`users_idusers`)
);

CREATE TABLE `comments` (
  `idcomments` int(10) NOT NULL AUTO_INCREMENT,
  `forumthread_id` int(10) NOT NULL DEFAULT 0,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `language_id` int(10) DEFAULT NULL,
  `written` datetime DEFAULT NULL,
  `text` longtext DEFAULT NULL,
  `timezone` tinytext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `last_index` datetime DEFAULT NULL,
  PRIMARY KEY (`idcomments`),
  KEY `comments_FKIndex1` (`language_id`),
  KEY `comments_FKIndex2` (`users_idusers`),
  KEY `comments_FKIndex3` (`forumthread_id`)
);

CREATE TABLE IF NOT EXISTS `comment_appends` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `comment_id` int(10) NOT NULL,
  `users_idusers` int(10) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `comment_appends_comment_idx` (`comment_id`)
);

CREATE TABLE `comments_search` (
  `searchwordlist_idsearchwordlist` int(10) NOT NULL DEFAULT 0,
  `comment_id` int(10) NOT NULL DEFAULT 0,
  `word_count` int(10) NOT NULL DEFAULT 1,
  PRIMARY KEY (`searchwordlist_idsearchwordlist`,`comment_id`),
  KEY `searchwordlist_has_comments_FKIndex1` (`searchwordlist_idsearchwordlist`),
  KEY `searchwordlist_has_comments_FKIndex2` (`comment_id`)
);

CREATE TABLE `faq` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `category_id` int(10) DEFAULT NULL,
  `language_id` int(10) DEFAULT NULL,
  `author_id` int(10) NOT NULL DEFAULT 0,
  `answer` mediumtext DEFAULT NULL,
  `question` mediumtext DEFAULT NULL,
  `description` VARCHAR(255) DEFAULT '',
  `priority` INT NOT NULL DEFAULT 0,
  `deleted_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `Table_21_FKIndex1` (`author_id`),
  KEY `Table_21_FKIndex2` (`language_id`),
  KEY `Table_21_FKIndex3` (`category_id`)
);

CREATE TABLE `faq_categories` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `parent_category_id` int(10) DEFAULT NULL,
  `language_id` int(10) DEFAULT NULL,
  `name` tinytext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `priority` INT NOT NULL DEFAULT 0,
  `updated_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
);

CREATE TABLE IF NOT EXISTS `faq_revisions` (
  `id` int NOT NULL AUTO_INCREMENT,
  `faq_id` int NOT NULL,
  `users_idusers` int NOT NULL,
  `question` mediumtext,
  `answer` mediumtext,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `timezone` tinytext DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `faq_revisions_faq_idx` (`faq_id`)
);

CREATE TABLE `forumcategory` (
  `idforumcategory` int(10) NOT NULL AUTO_INCREMENT,
  `forumcategory_idforumcategory` int(10) NOT NULL DEFAULT 0,
  `language_id` int(10) DEFAULT NULL,
  `title` tinytext DEFAULT NULL,
  `description` mediumtext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idforumcategory`),
  KEY `forumcategory_FKIndex1` (`forumcategory_idforumcategory`),
  KEY `forumcategory_FKIndex2` (`language_id`)
);

CREATE TABLE `forumthread` (
  `idforumthread` int(10) NOT NULL AUTO_INCREMENT,
  `firstpost` int(10) NOT NULL DEFAULT 0,
  `lastposter` int(10) NOT NULL DEFAULT 0,
  `forumtopic_idforumtopic` int(10) NOT NULL DEFAULT 0,
  `comments` int(10) DEFAULT NULL,
  `lastaddition` datetime DEFAULT NULL,
  `locked` tinyint(1) DEFAULT NULL,
  `reply_to_comment_id` int(10) DEFAULT NULL,
  `reply_to_thread_id` int(10) DEFAULT NULL,
  KEY `forumthread_reply_to_thread_id` (`reply_to_thread_id`, `reply_to_comment_id`),
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idforumthread`),
  KEY `forumdiscussions_FKIndex1` (`forumtopic_idforumtopic`),
  KEY `forumthread_FKIndex2` (`lastposter`),
  KEY `forumthread_FKIndex3` (`firstpost`)
);

CREATE TABLE `forumtopic` (
  `idforumtopic` int(10) NOT NULL AUTO_INCREMENT,
  `lastposter` int(10) NOT NULL DEFAULT 0,
  `forumcategory_idforumcategory` int(10) NOT NULL DEFAULT 0,
  `language_id` int(10) DEFAULT NULL,
  `title` tinytext DEFAULT NULL,
  `description` mediumtext DEFAULT NULL,
  `threads` int(10) DEFAULT NULL,
  `comments` int(10) DEFAULT NULL,
  `lastaddition` datetime DEFAULT NULL,
  `handler` varchar(32) NOT NULL DEFAULT '',
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idforumtopic`),
  KEY `forumtopic_FKIndex1` (`forumcategory_idforumcategory`),
  KEY `forumtopic_FKIndex2` (`lastposter`),
  KEY `forumtopic_FKIndex3` (`language_id`)
);

CREATE TABLE `imageboard` (
  `idimageboard` int(10) NOT NULL AUTO_INCREMENT,
  `imageboard_idimageboard` int(10) DEFAULT NULL,
  `title` tinytext DEFAULT NULL,
  `description` tinytext DEFAULT NULL,
  `approval_required` tinyint(1) NOT NULL DEFAULT 0,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idimageboard`),
  KEY `imageboard_FKIndex1` (`imageboard_idimageboard`)
);

CREATE TABLE `imagepost` (
  `idimagepost` int(10) NOT NULL AUTO_INCREMENT,
  `forumthread_id` int(10) NOT NULL DEFAULT 0,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `imageboard_idimageboard` int(10) DEFAULT NULL,
  `posted` datetime DEFAULT NULL,
  `timezone` tinytext DEFAULT NULL,
  `description` mediumtext DEFAULT NULL,
  `thumbnail` tinytext DEFAULT NULL,
  `fullimage` tinytext DEFAULT NULL,
  `file_size` int(10) NOT NULL DEFAULT 0,
  `approved` tinyint(1) NOT NULL DEFAULT 0,
  `deleted_at` datetime DEFAULT NULL,
  `last_index` datetime DEFAULT NULL,
  PRIMARY KEY (`idimagepost`),
  KEY `imagepost_FKIndex1` (`imageboard_idimageboard`),
  KEY `imagepost_FKIndex2` (`users_idusers`),
  KEY `imagepost_FKIndex3` (`forumthread_id`)
);


CREATE TABLE `imagepost_search` (
  `image_post_id` int(10) NOT NULL DEFAULT 0,
  `searchwordlist_idsearchwordlist` int(10) NOT NULL DEFAULT 0,
  `word_count` int(10) NOT NULL DEFAULT 1,
  PRIMARY KEY (`image_post_id`,`searchwordlist_idsearchwordlist`),
  KEY `imagepostSearch_FKIndex1` (`image_post_id`),
  KEY `imagepostSearch_FKIndex2` (`searchwordlist_idsearchwordlist`)
);

CREATE TABLE `language` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `nameof` tinytext DEFAULT NULL,
  PRIMARY KEY (`id`)
);

CREATE TABLE `linker` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `language_id` int(10) DEFAULT NULL,
  `author_id` int(10) NOT NULL DEFAULT 0,
  `category_id` int(10) DEFAULT NULL,
  `thread_id` int(10) NOT NULL DEFAULT 0,
  `title` tinytext DEFAULT NULL,
  `url` tinytext DEFAULT NULL,
  `description` tinytext DEFAULT NULL,
  `listed` datetime DEFAULT NULL,
  `timezone` tinytext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `last_index` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `linker_FKIndex1` (`thread_id`),
  KEY `linker_FKIndex2` (`category_id`),
  KEY `linker_FKIndex3` (`author_id`),
  KEY `linker_FKIndex4` (`language_id`)
);

CREATE TABLE `linker_category` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `position` int(10) NOT NULL DEFAULT 0,
  `title` tinytext DEFAULT NULL,
  `sortorder` int(10) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`)
);

CREATE TABLE `linker_queue` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `language_id` int(10) DEFAULT NULL,
  `submitter_id` int(10) NOT NULL DEFAULT 0,
  `category_id` int(10) DEFAULT NULL,
  `title` tinytext DEFAULT NULL,
  `url` tinytext DEFAULT NULL,
  `description` mediumtext DEFAULT NULL,
  `timezone` tinytext DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `linkerQueue_FKIndex1` (`category_id`),
  KEY `linkerQueue_FKIndex2` (`submitter_id`),
  KEY `linkerQueue_FKIndex3` (`language_id`)
);

CREATE TABLE `linker_search` (
  `searchwordlist_idsearchwordlist` int(10) NOT NULL DEFAULT 0,
  `linker_id` int(10) NOT NULL DEFAULT 0,
  `word_count` int(10) NOT NULL DEFAULT 1,
  PRIMARY KEY (`searchwordlist_idsearchwordlist`,`linker_id`),
  KEY `searchwordlist_has_linker_FKIndex1` (`searchwordlist_idsearchwordlist`),
  KEY `searchwordlist_has_linker_FKIndex2` (`linker_id`)
);

CREATE TABLE `roles` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `can_login` tinyint(1) NOT NULL DEFAULT 0,
  `is_admin` tinyint(1) NOT NULL DEFAULT 0,
  `private_labels` tinyint(1) NOT NULL DEFAULT 1,
  `public_profile_allowed_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `roles_name_idx` (`name`)
);

CREATE TABLE `user_roles` (
  `iduser_roles` int(10) NOT NULL AUTO_INCREMENT,
  `users_idusers` int(10) NOT NULL,
  `role_id` int(10) NOT NULL,
  PRIMARY KEY (`iduser_roles`),
  KEY `user_roles_user_idx` (`users_idusers`),
  KEY `user_roles_role_idx` (`role_id`)
);

CREATE TABLE `grants` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `user_id` int(10) DEFAULT NULL,
  `role_id` int(10) DEFAULT NULL,
  `section` varchar(64) NOT NULL,
  `item` varchar(64) DEFAULT NULL,
  `rule_type` varchar(32) NOT NULL,
  `item_id` int(10) DEFAULT NULL,
  `item_rule` varchar(64) DEFAULT NULL,
  `action` varchar(64) NOT NULL,
  `extra` varchar(64) DEFAULT NULL,
  `active` tinyint(1) NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`)
);

CREATE TABLE `preferences` (
  `idpreferences` int(10) NOT NULL AUTO_INCREMENT,
  `language_id` int(10) DEFAULT NULL,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `emailforumupdates` tinyint(1) DEFAULT 0,
  optional_email_generation BIGINT NOT NULL DEFAULT 0,
  `page_size` int(10) NOT NULL DEFAULT 15,
  `auto_subscribe_replies` tinyint(1) NOT NULL DEFAULT 1,
  `timezone` tinytext DEFAULT NULL,
  `custom_css` text DEFAULT NULL,
  `daily_digest_hour` int DEFAULT NULL,
  `daily_digest_mark_read` tinyint(1) NOT NULL DEFAULT 0,
  `last_digest_sent_at` datetime DEFAULT NULL,
  `weekly_digest_day` INT DEFAULT NULL,
  `weekly_digest_hour` INT DEFAULT NULL,
  `last_weekly_digest_sent_at` DATETIME DEFAULT NULL,
  `monthly_digest_day` INT DEFAULT NULL,
  `monthly_digest_hour` INT DEFAULT NULL,
  `last_monthly_digest_sent_at` DATETIME DEFAULT NULL,
  `image_safe_dimension` VARCHAR(50) DEFAULT NULL,
  PRIMARY KEY (`idpreferences`),
  KEY `preferences_FKIndex1` (`users_idusers`),
  KEY `preferences_FKIndex2` (`language_id`)
);

CREATE TABLE forum_reply_email_activities (
    recipient_id INT NOT NULL,
    activity_position BIGINT NOT NULL,
    thread_id INT NOT NULL,
    window_end BIGINT NOT NULL,
    preference_generation BIGINT NOT NULL DEFAULT 0,
    claim_count INT NOT NULL DEFAULT 0,
    lease_token VARCHAR(36) DEFAULT NULL,
    lease_until BIGINT NOT NULL DEFAULT 0,
    attempted_at BIGINT DEFAULT NULL,
    sent_at BIGINT DEFAULT NULL,
    attempt_count INT NOT NULL DEFAULT 0,
    next_attempt_at BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (recipient_id, activity_position)
);
CREATE INDEX forum_reply_email_due ON forum_reply_email_activities (sent_at, attempted_at, window_end, lease_until, next_attempt_at, recipient_id);
CREATE INDEX forum_reply_email_window ON forum_reply_email_activities (recipient_id, window_end, lease_token);

CREATE TABLE `searchwordlist` (
  `idsearchwordlist` int(10) NOT NULL AUTO_INCREMENT,
  `word` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`idsearchwordlist`),
  UNIQUE KEY `searchwordlist_word_idx` (`word`)
);

CREATE TABLE `searchwordlist_has_linker` (
  `searchwordlist_idsearchwordlist` int(10) NOT NULL DEFAULT 0,
  `linker_id` int(10) NOT NULL DEFAULT 0,
  PRIMARY KEY (`searchwordlist_idsearchwordlist`,`linker_id`),
  KEY `searchwordlist_has_linker_FKIndex1` (`searchwordlist_idsearchwordlist`),
  KEY `searchwordlist_has_linker_FKIndex2` (`linker_id`)
);

CREATE TABLE `site_news` (
  `idsiteNews` int(10) NOT NULL AUTO_INCREMENT,
  `forumthread_id` int(10) NOT NULL DEFAULT 0,
  `language_id` int(10) DEFAULT NULL,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `news` longtext DEFAULT NULL,
  `occurred` datetime DEFAULT NULL,
  `timezone` tinytext DEFAULT NULL,
  `last_index` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idsiteNews`),
  KEY `siteNews_FKIndex1` (`users_idusers`),
  KEY `siteNews_FKIndex2` (`language_id`),
  KEY `siteNews_FKIndex3` (`forumthread_id`)
);

CREATE TABLE `site_news_search` (
  `site_news_id` int(10) NOT NULL DEFAULT 0,
  `searchwordlist_idsearchwordlist` int(10) NOT NULL DEFAULT 0,
  `word_count` int(10) NOT NULL DEFAULT 1,
  PRIMARY KEY (`site_news_id`,`searchwordlist_idsearchwordlist`),
  KEY `siteNews_has_searchwordlist_FKIndex1` (`site_news_id`),
  KEY `siteNews_has_searchwordlist_FKIndex2` (`searchwordlist_idsearchwordlist`)
);


CREATE TABLE `user_language` (
  `iduserlang` int(10) NOT NULL AUTO_INCREMENT,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `language_id` int(10) NOT NULL DEFAULT 0,
  PRIMARY KEY (`iduserlang`),
  KEY `userpref_FKIndex1` (`language_id`),
  KEY `userpref_FKIndex2` (`users_idusers`)
);

CREATE TABLE `users` (
  `idusers` int(10) NOT NULL AUTO_INCREMENT,
  `username` varchar(255) DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `public_profile_enabled_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idusers`),
  UNIQUE KEY `users_username_idx` (`username`)
);

CREATE TABLE `passwords` (
  `id` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `passwd` tinytext NOT NULL,
  `passwd_algorithm` tinytext,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `passwords_user_idx` (`users_idusers`)
);

CREATE TABLE `user_emails` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL,
  `email` varchar(255) NOT NULL DEFAULT '',
  `verified_at` datetime DEFAULT NULL,
  `last_verification_code` varchar(64) DEFAULT NULL,
  `verification_expires_at` datetime DEFAULT NULL,
  `notification_priority` int NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `user_emails_email_code_idx` (`email`(255),`last_verification_code`),
  KEY `user_emails_user_idx` (`user_id`)
);


CREATE TABLE `writing` (
  `idwriting` int(10) NOT NULL AUTO_INCREMENT,
  `users_idusers` int(10) NOT NULL DEFAULT 0,
  `forumthread_id` int(10) NOT NULL DEFAULT 0,
  `language_id` int(10) DEFAULT NULL,
  `writing_category_id` int(10) NOT NULL DEFAULT 0,
  `title` tinytext DEFAULT NULL,
  `published` datetime DEFAULT NULL,
  `timezone` text DEFAULT NULL,
  `writing` longtext DEFAULT NULL,
  `abstract` mediumtext DEFAULT NULL,
  `private` tinyint(1) DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `last_index` datetime DEFAULT NULL,
  PRIMARY KEY (`idwriting`),
  KEY `writing_FKIndex1` (`writing_category_id`),
  KEY `writing_FKIndex2` (`language_id`),
  KEY `writing_FKIndex3` (`forumthread_id`),
  KEY `writing_FKIndex4` (`users_idusers`)
);

CREATE TABLE `writing_category` (
  `idwritingCategory` int(10) NOT NULL AUTO_INCREMENT,
  `writing_category_id` int(10) DEFAULT NULL,
  `title` tinytext DEFAULT NULL,
  `description` tinytext DEFAULT NULL,
  PRIMARY KEY (`idwritingCategory`),
  KEY `writingCategory_FKIndex1` (`writing_category_id`)
);

CREATE TABLE `writing_search` (
  `searchwordlist_idsearchwordlist` int(10) NOT NULL DEFAULT 0,
  `writing_id` int(10) NOT NULL DEFAULT 0,
  `word_count` int(10) NOT NULL DEFAULT 1,
  PRIMARY KEY (`searchwordlist_idsearchwordlist`,`writing_id`),
  KEY `searchwordlist_has_writing_FKIndex1` (`searchwordlist_idsearchwordlist`),
  KEY `searchwordlist_has_writing_FKIndex2` (`writing_id`)
);


CREATE TABLE IF NOT EXISTS `api_keys` (
  `id` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `api_key` varchar(255) NOT NULL,
  `name` varchar(255) NOT NULL,
  `scopes` text NOT NULL,
  `expires_at` datetime DEFAULT NULL,
  `last_used_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `revoked_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `api_keys_key_idx` (`api_key`)
);

-- Track schema upgrades.
CREATE TABLE IF NOT EXISTS `goose_db_version` (
  `id` serial NOT NULL,
  `version_id` bigint NOT NULL,
  `is_applied` boolean NOT NULL,
  `tstamp` timestamp NULL default now(),
  PRIMARY KEY (`id`)
);

CREATE TABLE IF NOT EXISTS `schema_version` (
  `version` int NOT NULL
);

-- Store subscribed users for notifications.
CREATE TABLE IF NOT EXISTS `subscriptions` (
  `id` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `method` varchar(16) NOT NULL DEFAULT 'internal',
  `pattern` varchar(255) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
);

-- Queue outbound emails.
CREATE TABLE IF NOT EXISTS `digest_deliveries` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL,
  `dismiss_notifications` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `acknowledged_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `digest_deliveries_user_idx` (`user_id`)
);

CREATE TABLE IF NOT EXISTS `digest_delivery_notifications` (
  `digest_delivery_id` int NOT NULL,
  `notification_id` int NOT NULL,
  PRIMARY KEY (`digest_delivery_id`, `notification_id`),
  KEY `digest_delivery_notifications_notification_idx` (`notification_id`)
);

CREATE TABLE IF NOT EXISTS `pending_emails` (
  `id` int NOT NULL AUTO_INCREMENT,
  `to_user_id` int DEFAULT NULL,
  `direct_email` tinyint(1) NOT NULL DEFAULT 0,
  `body` text NOT NULL,
  `error_count` int NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `sent_at` datetime DEFAULT NULL,
  `digest_delivery_id` int DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `pending_emails_digest_delivery_idx` (`digest_delivery_id`)
);

CREATE TABLE IF NOT EXISTS `pending_passwords` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL,
  `passwd` tinytext NOT NULL,
  `passwd_algorithm` tinytext NOT NULL,
  `verification_code` varchar(64) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `verified_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `pending_password_code_idx` (`verification_code`),
  KEY `pending_password_user_idx` (`user_id`)
);

-- Internal notification list.
CREATE TABLE IF NOT EXISTS `notifications` (
  `id` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `link` text,
  `message` text,
  `activity_key` varchar(255) DEFAULT NULL,
  `priority` tinyint unsigned NOT NULL DEFAULT 0,
  `resource_type` varchar(64) DEFAULT NULL,
  `resource_id` int DEFAULT NULL,
  `activity_position` bigint DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `read_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `notifications_recipient_activity_idx` (`users_idusers`, `activity_key`),
  KEY `notifications_recipient_resource_activity_idx` (`users_idusers`, `resource_type`, `resource_id`, `activity_position`)
);

-- Persist errors from asynchronous workers.
CREATE TABLE IF NOT EXISTS `dead_letters` (
  `id` int NOT NULL AUTO_INCREMENT,
  `message` text NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
);

-- Track active user sessions.
CREATE TABLE IF NOT EXISTS `sessions` (
  `session_id` varchar(128) NOT NULL,
  `users_idusers` int NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`session_id`),
  KEY `sessions_user_idx` (`users_idusers`)
);

-- Site announcements referencing promoted news posts.
CREATE TABLE IF NOT EXISTS `site_announcements` (
  `id` int NOT NULL AUTO_INCREMENT,
  `site_news_id` int NOT NULL,
  `active` tinyint(1) NOT NULL DEFAULT 1,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `site_announcements_news_idx` (`site_news_id`)
);

-- Track failed login attempts.
CREATE TABLE IF NOT EXISTS `login_attempts` (
  `id` int NOT NULL AUTO_INCREMENT,
  `username` varchar(255) NOT NULL,
  `ip_address` varchar(45) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
);

-- IP addresses banned from accessing the site.
CREATE TABLE IF NOT EXISTS `banned_ips` (
  `id` int NOT NULL AUTO_INCREMENT,
  `ip_net` varchar(50) NOT NULL,
  `reason` text,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `expires_at` datetime DEFAULT NULL,
  `canceled_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `banned_ips_ip_idx` (`ip_net`)
);

-- Optional template overrides for dynamic content.
CREATE TABLE IF NOT EXISTS `template_overrides` (
  `name` varchar(128) NOT NULL,
  `body` text NOT NULL,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`name`)
);

-- Audit log of administrative actions.
CREATE TABLE IF NOT EXISTS `audit_log` (
  `id` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `action` text NOT NULL,
  `path` text NOT NULL,
  `details` text,
  `data` text,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `audit_log_user_idx` (`users_idusers`)
);

CREATE TABLE IF NOT EXISTS `deactivated_users` (
  `idusers` int NOT NULL,
  `email` tinytext,
  `passwd` tinytext,
  `passwd_algorithm` tinytext,
  `username` tinytext,
  `deleted_at` datetime DEFAULT NULL,
  `restored_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idusers`)
);

CREATE TABLE IF NOT EXISTS `deactivated_comments` (
  `idcomments` int NOT NULL,
  `forumthread_id` int NOT NULL,
  `users_idusers` int NOT NULL,
  `language_id` int DEFAULT NULL,
  `written` datetime,
  `text` longtext,
  `timezone` tinytext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `restored_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idcomments`)
);

CREATE TABLE IF NOT EXISTS `deactivated_writings` (
  `idwriting` int NOT NULL,
  `users_idusers` int NOT NULL,
  `forumthread_id` int NOT NULL,
  `language_id` int DEFAULT NULL,
  `writing_category_id` int NOT NULL,
  `title` tinytext,
  `published` datetime,
  `timezone` text DEFAULT NULL,
  `writing` longtext,
  `abstract` mediumtext,
  `private` tinyint(1) DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `restored_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idwriting`)
);

CREATE TABLE IF NOT EXISTS `deactivated_blogs` (
  `idblogs` int NOT NULL,
  `forumthread_id` int NOT NULL,
  `users_idusers` int NOT NULL,
  `language_id` int DEFAULT NULL,
  `blog` longtext,
  `written` datetime,
  `timezone` tinytext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `restored_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idblogs`)
);

CREATE TABLE IF NOT EXISTS `deactivated_imageposts` (
  `idimagepost` int NOT NULL,
  `forumthread_id` int NOT NULL,
  `users_idusers` int NOT NULL,
  `imageboard_idimageboard` int DEFAULT NULL,
  `posted` datetime,
  `timezone` tinytext DEFAULT NULL,
  `description` tinytext,
  `thumbnail` tinytext,
  `fullimage` tinytext,
  `file_size` int NOT NULL,
  `approved` tinyint(1) DEFAULT 0,
  `deleted_at` datetime DEFAULT NULL,
  `restored_at` datetime DEFAULT NULL,
  PRIMARY KEY (`idimagepost`)
);

CREATE TABLE IF NOT EXISTS `deactivated_linker` (
  `id` int NOT NULL,
  `language_id` int DEFAULT NULL,
  `author_id` int NOT NULL,
  `category_id` int DEFAULT NULL,
  `thread_id` int NOT NULL,
  `title` tinytext,
  `url` tinytext,
  `description` tinytext,
  `listed` datetime,
  `timezone` tinytext DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `restored_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
);


CREATE TABLE IF NOT EXISTS `uploaded_images` (
  `iduploadedimage` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `path` tinytext,
  `width` int DEFAULT NULL,
  `height` int DEFAULT NULL,
  `file_size` int NOT NULL,
  `uploaded` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`iduploadedimage`),
  KEY `uploaded_images_user_idx` (`users_idusers`)
);

CREATE TABLE IF NOT EXISTS `thread_images` (
  `idthread_image` int NOT NULL AUTO_INCREMENT,
  `forumthread_id` int NOT NULL,
  `path` tinytext,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`idthread_image`),
  KEY `thread_images_thread_idx` (`forumthread_id`)
);

-- Comments from admins about users
CREATE TABLE IF NOT EXISTS `admin_user_comments` (
  `id` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `comment` text NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `admin_user_comments_user_idx` (`users_idusers`)
);


-- Queue user requests requiring administrator action
CREATE TABLE IF NOT EXISTS `admin_request_queue` (
  `id` int NOT NULL AUTO_INCREMENT,
  `users_idusers` int NOT NULL,
  `change_table` varchar(255) NOT NULL,
  `change_field` varchar(255) NOT NULL,
  `change_row_id` int NOT NULL,
  `change_value` text,
  `contact_options` text,
  `status` varchar(20) NOT NULL DEFAULT 'pending',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `acted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `admin_request_queue_user_idx` (`users_idusers`)
);

-- Comments for administrator requests
CREATE TABLE IF NOT EXISTS `admin_request_comments` (
  `id` int NOT NULL AUTO_INCREMENT,
  `request_id` int NOT NULL,
  `comment` text NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `admin_request_comments_request_idx` (`request_id`)
);

CREATE TABLE IF NOT EXISTS `external_links` (
  `id` int NOT NULL AUTO_INCREMENT,
  `url` text NOT NULL,
  `url_hash` binary(32) GENERATED ALWAYS AS (unhex(sha2(`url`,256))) STORED,
  `clicks` int NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `updated_by` int DEFAULT NULL,
  `card_title` tinytext,
  `card_description` text,
  `card_image` tinytext,
  `card_image_cache` tinytext,
  `favicon_cache` tinytext,
  `card_duration` tinytext,
  `card_upload_date` tinytext,
  `card_author` tinytext,
  PRIMARY KEY (`id`),
  UNIQUE KEY `external_links_url_hash_idx` (`url_hash`)
);

CREATE TABLE `content_public_labels` (
  `id` int NOT NULL AUTO_INCREMENT,
  `item` varchar(64) NOT NULL,
  `item_id` int NOT NULL,
  `label` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `content_public_labels_uq` (`item`,`item_id`,`label`)
);

CREATE TABLE `content_private_labels` (
  `id` int NOT NULL AUTO_INCREMENT,
  `item` varchar(64) NOT NULL,
  `item_id` int NOT NULL,
  `user_id` int NOT NULL,
  `label` varchar(255) NOT NULL,
  `invert` tinyint(1) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `content_private_labels_uq` (`item`,`item_id`,`user_id`,`label`)
);

CREATE TABLE `content_label_status` (
  `id` int NOT NULL AUTO_INCREMENT,
  `item` varchar(255) NOT NULL,
  `item_id` int NOT NULL,
  `label` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `content_label_status_uq` (`item`,`item_id`,`label`)
);

CREATE TABLE `content_read_markers` (
  `id` int NOT NULL AUTO_INCREMENT,
  `item` varchar(64) NOT NULL,
  `item_id` int NOT NULL,
  `user_id` int NOT NULL,
  `last_comment_id` int NOT NULL,
  `last_activity_position` bigint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `content_read_markers_uq` (`item`,`item_id`,`user_id`)
);

CREATE TABLE `role_subscription_archetypes` (
  `id` int NOT NULL AUTO_INCREMENT,
  `role_id` int NOT NULL,
  `archetype_name` varchar(128) NOT NULL,
  `pattern` varchar(255) NOT NULL,
  `method` varchar(16) NOT NULL DEFAULT 'internal',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `role_subscription_archetypes_role_idx` (`role_id`)
);

CREATE TABLE scheduler_state (
    task_name VARCHAR(64) NOT NULL PRIMARY KEY,
    last_run_at DATETIME DEFAULT NULL,
    metadata TEXT DEFAULT NULL
);

CREATE TABLE IF NOT EXISTS image_cache_entries (
  id varchar(255) NOT NULL,
  source_url text DEFAULT NULL,
  source_kind varchar(32) NOT NULL DEFAULT 'unknown',
  status varchar(32) NOT NULL DEFAULT 'ready',
  created_at datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  last_used_at datetime DEFAULT NULL,
  fetched_at datetime DEFAULT NULL,
  expires_at datetime DEFAULT NULL,
  content_expires_at datetime DEFAULT NULL,
  content_type varchar(128) DEFAULT NULL,
  size_bytes bigint DEFAULT NULL,
  width int DEFAULT NULL,
  height int DEFAULT NULL,
  checksum varchar(128) DEFAULT NULL,
  thumbnail_id varchar(255) DEFAULT NULL,
  uploaded_image_id int DEFAULT NULL,
  error_message text DEFAULT NULL,
  retry_count int NOT NULL DEFAULT 0,
  last_attempt_at datetime DEFAULT NULL,
  next_attempt_at datetime DEFAULT NULL,
  PRIMARY KEY (id),
  KEY image_cache_entries_source_kind_expires_idx (source_kind, expires_at),
  KEY image_cache_entries_status_created_idx (status, created_at),
  KEY image_cache_entries_last_used_idx (last_used_at),
  KEY image_cache_entries_next_attempt_idx (status, next_attempt_at),
  KEY image_cache_entries_uploaded_image_idx (uploaded_image_id)
);

-- Set the schema version to the latest migration.
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (92, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (93, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (94, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (95, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (96, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (97, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (98, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (99, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (100, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (101, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (102, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (103, 1);



CREATE TABLE user_passkeys (
    id INT NOT NULL AUTO_INCREMENT,
    user_id INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    backup_eligible BOOLEAN DEFAULT NULL,
    backup_state BOOLEAN DEFAULT NULL,
    credential_id BLOB NOT NULL,
    public_key BLOB NOT NULL,
    attestation_type VARCHAR(255) NOT NULL,
    aaguid BLOB NOT NULL,
    sign_count INT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    last_used_at DATETIME DEFAULT NULL,
    expires_at DATETIME DEFAULT NULL,
    PRIMARY KEY (id),
    KEY user_passkeys_user_idx (user_id),
    UNIQUE KEY user_passkeys_cred_idx (credential_id(255))
);
CREATE TABLE IF NOT EXISTS pending_actions (
    id VARCHAR(128) NOT NULL PRIMARY KEY,
    uid INT NOT NULL,
    browser_id VARCHAR(128) NOT NULL,
    action_type VARCHAR(128) NOT NULL,
    form_data MEDIUMTEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    consumed_at TIMESTAMP NULL,
    FOREIGN KEY (uid) REFERENCES users(idusers) ON DELETE CASCADE
);
CREATE INDEX idx_pending_actions_expires_at ON pending_actions (expires_at);
CREATE INDEX idx_pending_actions_uid ON pending_actions (uid);

CREATE TABLE IF NOT EXISTS durable_jobs (
    id BIGINT NOT NULL AUTO_INCREMENT,
    job_type VARCHAR(64) NOT NULL,
    dedupe_key VARCHAR(255) NOT NULL,
    active_dedupe_key VARCHAR(255) DEFAULT NULL,
    target_type VARCHAR(64) NOT NULL,
    target_id BIGINT NOT NULL DEFAULT 0,
    target_key VARCHAR(512) NOT NULL DEFAULT '',
    target_revision BIGINT NOT NULL DEFAULT 0,
    needs_rerun TINYINT(1) NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 5,
    run_after DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    lease_owner VARCHAR(128) DEFAULT NULL,
    lease_token VARCHAR(64) DEFAULT NULL,
    lease_expires_at DATETIME DEFAULT NULL,
    last_error TEXT DEFAULT NULL,
    created_by_user_id INT DEFAULT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    completed_at DATETIME DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_durable_jobs_active_dedupe (active_dedupe_key),
    KEY idx_durable_jobs_claim (status, run_after, lease_expires_at),
    KEY idx_durable_jobs_dedupe (dedupe_key),
    KEY idx_durable_jobs_completed (status, completed_at)
);

CREATE TABLE IF NOT EXISTS durable_job_cooldowns (
    dedupe_key VARCHAR(255) NOT NULL,
    cooldown_until DATETIME NOT NULL,
    last_error TEXT DEFAULT NULL,
    last_notified_at DATETIME DEFAULT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (dedupe_key),
    KEY idx_durable_job_cooldowns_until (cooldown_until)
);

CREATE TABLE IF NOT EXISTS search_dirty_targets (
    target_type VARCHAR(64) NOT NULL,
    target_id INT NOT NULL,
    revision BIGINT NOT NULL DEFAULT 1,
    indexed_revision BIGINT NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (target_type, target_id)
);

INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (104, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (105, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (106, 1);
INSERT INTO `goose_db_version` (`version_id`, `is_applied`) VALUES (107, 1);
INSERT INTO `schema_version` (`version`) VALUES (107);
