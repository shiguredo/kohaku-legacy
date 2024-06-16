SET allow_experimental_object_type = 1;

DROP TABLE IF EXISTS sora_rtc_stats;
CREATE TABLE IF NOT EXISTS sora_rtc_stats (
    -- マイクロ秒
    timestamp DateTime64(6, 'UTC'),

    version String,
    label String,
    node_name String,

    multistream UInt8,
    simulcast UInt8,
    spotlight UInt8,

    role Enum8('sendrecv' = 1, 'sendonly' = 2, 'recvonly' = 3),

    channel_id String,
    session_id String,
    client_id String,
    connection_id String,

    -- マイクロ秒
    rtc_stats_timestamp DateTime64(6, 'UTC'),
    rtc_stats_type String,
    rtc_stats_id String,

    rtc_stats_data JSON,

    -- TTL に使うので DateTime にしている
    created_at DateTime('UTC') DEFAULT now()
) ENGINE = MergeTree()
PRIMARY KEY (connection_id, timestamp)
TTL created_at + INTERVAL 14 DAY DELETE