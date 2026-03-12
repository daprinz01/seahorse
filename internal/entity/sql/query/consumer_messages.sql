-- name: GetAllConsumerMessages :many
select * from consumer_messages;
-- name: GetConsumerMessages :many
select cm.id, cm.created_at, cm.last_updated_at, ct.consumer_topic_name, cm.message  from consumer_messages cm 
 inner join consumer_topics ct on cm.consumer_topic_id=ct.id and ct.consumer_topic_name=$1 and cm.created_at >= $2;
-- name: GetConsumerMessagesByTopicID :many
select * from consumer_messages cm where cm.consumer_topic_id=$1 and cm.created_at >= $2 and cm.id not in (select pe.consumer_message_id from processed_events pe where pe.consumer_group_id=$3);
-- name: GetConsumerMessage :one
select * from consumer_messages where id=$1 limit 1;
-- name: AddConsumerMessage :one
insert into consumer_messages
 (consumer_topic_id, "message")
 values ($1, $2)
 RETURNING id;
-- name: DeleteConsumerMessage :exec
delete from consumer_messages where id=$1;
-- name: DeleteConsumerMessageByTopicName :exec
delete from consumer_messages where consumer_topic_id=(select id from consumer_topics where consumer_topic_name=$1);