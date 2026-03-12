-- name: GetAllConsumerProcessingQueue :many
select cpq.id, cpq.created_at, cpq.last_updated_at, cg.consumer_group_name, cg.server_address, ct.consumer_topic_name, cm.message  from consumer_processing_queue cpq
 inner join available_consumers ac on cpq.available_consumer_id=ac.id
 inner join consumer_groups cg on ac.consumer_group_id=cg.id
 inner join consumer_messages cm on cpq.consumer_message_id=cm.id
 inner join consumer_topics ct on cm.consumer_topic_id=ct.id;
-- name: GetConsumerProcessingQueue :one
select cpq.id, cpq.created_at, cpq.last_updated_at, cg.consumer_group_name, cg.server_address, ct.consumer_topic_name, cm.message, cg.id as group_id, cm.id as message_id  from consumer_processing_queue cpq
 inner join available_consumers ac on cpq.available_consumer_id=ac.id
 inner join consumer_groups cg on ac.consumer_group_id=cg.id
 inner join consumer_messages cm on cpq.consumer_message_id=cm.id
 inner join consumer_topics ct on cm.consumer_topic_id=ct.id and cpq.id=$1 limit 1;
-- name: GetNewEventsToProcess :many
select cpq.id, cpq.created_at, cpq.last_updated_at, cg.consumer_group_name, cg.server_address, ct.consumer_topic_name, cm.message  from consumer_processing_queue cpq
 inner join available_consumers ac on cpq.available_consumer_id=ac.id
 inner join consumer_groups cg on ac.consumer_group_id=cg.id
 inner join consumer_messages cm on cpq.consumer_message_id=cm.id
 inner join consumer_topics ct on cm.consumer_topic_id=ct.id and cpq.message_status=1 and retry_count = 0 order by cpq.created_at desc limit $1;
-- name: GetFailedNewEventsForRetrial :many
select cpq.id, cpq.created_at, cpq.last_updated_at, cg.consumer_group_name, cg.server_address, ct.consumer_topic_name, cm.message  from consumer_processing_queue cpq
  inner join available_consumers ac on cpq.available_consumer_id=ac.id
 inner join consumer_groups cg on ac.consumer_group_id=cg.id
 inner join consumer_messages cm on cpq.consumer_message_id=cm.id
 inner join consumer_topics ct on cm.consumer_topic_id=ct.id and cpq.message_status=1 and cpq.retry_count > 0 and (NOW() > cpq.last_updated_at + (cpq.retry_count * INTERVAL '1 second')) order by cpq.created_at desc limit $1;
-- name: GetUnprocessedEvents :many
select cpq.id, cpq.created_at, cpq.last_updated_at, cg.consumer_group_name, cg.server_address, ct.consumer_topic_name, cm.message  from consumer_processing_queue cpq
 inner join available_consumers ac on cpq.available_consumer_id=ac.id
 inner join consumer_groups cg on ac.consumer_group_id=cg.id
 inner join consumer_messages cm on cpq.consumer_message_id=cm.id
 inner join consumer_topics ct on cm.consumer_topic_id=ct.id and cpq.message_status=3 and cpq.created_at > $1 and cpq.retry_count=0 and cm.id not in (select pe.consumer_message_id from processed_events pe where pe.consumer_group_id=ac.consumer_group_id) order by cpq.created_at desc limit $2;
-- name: GetUnprocessedEventsForRetrial :many
select cpq.id, cpq.created_at, cpq.last_updated_at, cg.consumer_group_name, cg.server_address, ct.consumer_topic_name, cm.message  from consumer_processing_queue cpq
  inner join available_consumers ac on cpq.available_consumer_id=ac.id
 inner join consumer_groups cg on ac.consumer_group_id=cg.id
 inner join consumer_messages cm on cpq.consumer_message_id=cm.id
 inner join consumer_topics ct on cm.consumer_topic_id=ct.id and cpq.message_status=3 and cpq.created_at > $1 and cpq.retry_count > 0 and cm.id not in (select pe.consumer_message_id from processed_events pe where pe.consumer_group_id=ac.consumer_group_id) and (NOW() > cpq.last_updated_at + (cpq.retry_count * INTERVAL '1 second')) order by cpq.created_at desc limit $2;
-- name: AddMessageToProcessingQueue :one
insert into consumer_processing_queue
 (available_consumer_id, consumer_message_id)
 values ($1, $2)
 RETURNING id;
-- name: MarkMessageForProcessing :exec
update consumer_processing_queue set message_status=2, last_updated_at=now() where id=$1;
-- name: MarkMessageAsSent :exec
update consumer_processing_queue set message_status=3, last_updated_at=now() where id=$1 and message_status!=4;
-- name: MarkMessageAsProcessed :exec
update consumer_processing_queue set message_status=4, last_updated_at=now() where id=$1;
-- name: IncrementNewMessageRetryCount :exec
update consumer_processing_queue set message_status=1, retry_count=retry_count+1, last_updated_at=now() where id=$1;
-- name: IncrementProcessedMessageRetryCount :exec
update consumer_processing_queue set message_status=3, retry_count=retry_count+1, last_updated_at=now() where id=$1;
-- name: DeleteMessageFromProcessingQueue :exec
delete from consumer_processing_queue where id=$1;
-- name: DeleteMessagesFromProcessingQueue :exec
delete from consumer_processing_queue where available_consumer_id=$1;
