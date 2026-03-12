 CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
 CREATE TABLE IF NOT EXISTS consumer_groups(
     id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
     created_at timestamptz NOT NULL DEFAULT (now()),
     last_updated_at timestamptz NOT NULL DEFAULT (now()),
     consumer_group_name VARCHAR(50) NOT NULL,
     server_address VARCHAR(255) NOT NULL,
     consumers_count INTEGER NOT NULL DEFAULT(1),
     CONSTRAINT "uc_consumer_group_name" UNIQUE ("consumer_group_name")
 );

 CREATE TABLE IF NOT EXISTS consumer_topics(
     id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(), 
     created_at timestamptz NOT NULL DEFAULT (now()),
     last_updated_at timestamptz NOT NULL DEFAULT (now()),
     consumer_topic_name VARCHAR(50) NOT NULL,
     CONSTRAINT "uc_consumer_topic_name" UNIQUE ("consumer_topic_name")
 );
 CREATE TABLE IF NOT EXISTS available_consumers(
    id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(), 
    created_at timestamptz NOT NULL DEFAULT (now()),
    last_updated_at timestamptz NOT NULL DEFAULT (now()),
    consumer_group_id uuid NOT NULL,
    consumer_topic_id uuid NOT NULL,
    ttl INTEGER NOT NULL,
    is_registration_completed BOOLEAN NOT NULL DEFAULT(FALSE),
    FOREIGN KEY ("consumer_group_id") REFERENCES consumer_groups ("id") ON DELETE CASCADE,
    FOREIGN KEY ("consumer_topic_id") REFERENCES consumer_topics ("id") ON DELETE CASCADE,
    CONSTRAINT "uc_consumer_group_id_consumer_topic_id" UNIQUE (consumer_group_id, consumer_topic_id)
 );

 CREATE TABLE IF NOT EXISTS consumer_messages(
     id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
     created_at timestamptz NOT NULL DEFAULT (now()),
     last_updated_at timestamptz NOT NULL DEFAULT (now()),
     consumer_topic_id uuid NOT NULL,
     "message" TEXT NOT NULL,
     FOREIGN KEY ("consumer_topic_id") REFERENCES consumer_topics ("id") ON DELETE CASCADE
 );

 CREATE TABLE IF NOT EXISTS consumer_processing_queue(
    id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
    created_at timestamptz NOT NULL DEFAULT (now()),
    last_updated_at timestamptz NOT NULL DEFAULT (now()),
    available_consumer_id uuid NOT NULL,
    consumer_message_id uuid NOT NULL,
    message_status INTEGER NOT NULL DEFAULT(1),
    retry_count INTEGER NOT NULL DEFAULT(0),
    FOREIGN KEY ("available_consumer_id") REFERENCES available_consumers ("id") ON DELETE CASCADE,
    FOREIGN KEY ("consumer_message_id") REFERENCES consumer_messages ("id") ON DELETE CASCADE,
    CONSTRAINT "uc_available_consumer_id_consumer_message_id" UNIQUE (available_consumer_id, consumer_message_id)
 );

 CREATE TABLE IF NOT EXISTS processed_events(
    id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
    created_at timestamptz NOT NULL DEFAULT (now()),
    last_updated_at timestamptz NOT NULL DEFAULT (now()),
    consumer_message_id uuid NOT NULL,
    consumer_group_id uuid NOT NULL,
    FOREIGN KEY ("consumer_message_id") REFERENCES consumer_messages ("id") ON DELETE CASCADE,
    FOREIGN KEY ("consumer_group_id") REFERENCES consumer_groups ("id") ON DELETE CASCADE,
    CONSTRAINT "uc_consumer_message_id_consumer_group_id" UNIQUE (consumer_message_id, consumer_group_id)
 );

 CREATE INDEX on "consumer_messages" ("created_at");
--  CREATE INDEX on "consumer_topics" ("topic_name");
--  CREATE INDEX on "email_messages" ("to");
--  CREATE INDEX on "email_messages" ("is_sent");
--  CREATE INDEX on "email_messages" ("subject");
