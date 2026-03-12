-- name: GetConsumerTopics :many
select * from consumer_topics;
-- name: GetConsumerTopic :one
select * from consumer_topics where id=$1 limit 1;
-- name: GetConsumerTopicByName :one
select * from consumer_topics where consumer_topic_name=$1 limit 1;
-- name: AddConsumerTopic :one
insert into consumer_topics
 (consumer_topic_name)
 values ($1)
 RETURNING id;
-- name: DeleteConsumerTopic :exec
delete from consumer_topics where id=$1;