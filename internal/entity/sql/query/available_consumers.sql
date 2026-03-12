-- name: GetAllAvailableConsumers :many
select ac.id, ct.consumer_topic_name, cg.consumer_group_name, cg.server_address, ac.ttl, ac.is_registration_completed, ac.consumer_group_id, ac.consumer_topic_id
 from available_consumers ac
 inner join consumer_topics ct on ac.consumer_topic_id=ct.id 
 inner join consumer_groups cg on ac.consumer_group_id=cg.id;
-- name: GetAvailableConsumers :many
select ac.id, ct.consumer_topic_name, cg.consumer_group_name, cg.server_address, ac.ttl, ac.is_registration_completed, ac.consumer_group_id, ac.consumer_topic_id
 from available_consumers ac
 inner join consumer_topics ct on ac.consumer_topic_id=ct.id 
 inner join consumer_groups cg on ac.consumer_group_id=cg.id and ct.consumer_topic_name=$1;

-- name: GetAvailableConsumerByTopicId :one
select ac.id, ct.consumer_topic_name, cg.consumer_group_name, cg.server_address, ac.ttl, ac.is_registration_completed, ac.consumer_group_id, ac.consumer_topic_id
 from available_consumers ac
 inner join consumer_topics ct on ac.consumer_topic_id=ct.id 
 inner join consumer_groups cg on ac.consumer_group_id=cg.id and ac.consumer_topic_id=$1 and ac.consumer_group_id=$2 limit 1;

-- name: GetAvailableConsumer :one
select * from available_consumers where id=$1 limit 1;
-- name: AddAvailableConsumer :one
insert into available_consumers
 (consumer_group_id, consumer_topic_id, ttl, is_registration_completed)
 values ($1, $2, $3, $4)
 RETURNING id;
-- name: UpdateAvailableConsumer :exec
update available_consumers set ttl = $1, is_registration_completed=$2, last_updated_at=now() where consumer_group_id=$3 and consumer_topic_id=$4;
-- name: DeleteAvailableConsumer :exec
delete from available_consumers where id=$1;
-- name: DeleteAvailableConsumerByGroupId :exec
delete from available_consumers where consumer_group_id=$1;