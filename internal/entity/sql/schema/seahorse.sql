 CREATE TABLE IF NOT EXISTS consumer_groups(
     id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
     created_at timestamptz NOT NULL DEFAULT (now()),
     last_updated_at timestamptz NOT NULL DEFAULT (now()),
     consumer_group_name VARCHAR(50) NOT NULL,
     server_address VARCHAR(255) NOT NULL,
     consumers_count INTEGER NOT NULL DEFAULT(0)
 );

 CREATE TABLE IF NOT EXISTS consumer_topics(
     id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(), 
     created_at timestamptz NOT NULL DEFAULT (now()),
     last_updated_at timestamptz NOT NULL DEFAULT (now()),
     consumer_topic_name VARCHAR(50) NOT NULL
 );
 CREATE TABLE IF NOT EXISTS available_consumers(
    id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(), 
    created_at timestamptz NOT NULL DEFAULT (now()),
    last_updated_at timestamptz NOT NULL DEFAULT (now()),
    consumer_group_id uuid NOT NULL,
    consumer_topic_id uuid NOT NULL,
    ttl INTEGER NOT NULL,
    is_registration_completed BOOLEAN NOT NULL DEFAULT(FALSE)
 );

 CREATE TABLE IF NOT EXISTS consumer_messages(
     id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
     created_at timestamptz NOT NULL DEFAULT (now()),
     last_updated_at timestamptz NOT NULL DEFAULT (now()),
     consumer_topic_id uuid NOT NULL,
     "message" TEXT NOT NULL
 );

 CREATE TABLE IF NOT EXISTS consumer_processing_queue(
    id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
    created_at timestamptz NOT NULL DEFAULT (now()),
    last_updated_at timestamptz NOT NULL DEFAULT (now()),
    available_consumer_id uuid NOT NULL,
    consumer_message_id uuid NOT NULL,
    message_status INTEGER NOT NULL DEFAULT(1),
    retry_count INTEGER NOT NULL DEFAULT(0)
 );

 CREATE TABLE IF NOT EXISTS processed_events(
    id uuid PRIMARY KEY DEFAULT UUID_GENERATE_V4(),
    created_at timestamptz NOT NULL DEFAULT (now()),
    last_updated_at timestamptz NOT NULL DEFAULT (now()),
    consumer_message_id uuid NOT NULL,
    consumer_group_id uuid NOT NULL
 );
