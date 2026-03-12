-- name: GetProcessedEvents :many
select * from processed_events;
-- name: GetProcessedEvent :one
select * from processed_events where id=$1 limit 1;
-- name: GetProcessedEventByMessageId :one
select * from processed_events where consumer_group_id=$1 and consumer_message_id=$2 limit 1;
-- name: AddProcessedEvent :one
insert into processed_events
 (consumer_group_id, consumer_message_id)
 values ($1, $2)
 RETURNING id;
-- name: DeleteProcessedEvent :exec
delete from processed_events where id=$1;