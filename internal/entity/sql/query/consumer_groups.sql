-- name: GetConsumerGroups :many
select * from consumer_groups;
-- name: GetConsumerGroup :one
select * from consumer_groups where id=$1 limit 1;
-- name: GetConsumerGroupByName :one
select * from consumer_groups where consumer_group_name=$1 limit 1;
-- name: AddConsumerGroup :one
insert into consumer_groups
 (consumer_group_name, server_address)
 values ($1, $2)
 RETURNING id;
-- name: UpdateConsumerGroup :exec
update consumer_groups set server_address = $1, last_updated_at=now() where id=$2;
-- name: IncreaseConsumerGroupCount :exec
update consumer_groups set consumers_count = consumers_count + 1, last_updated_at=now() where id=$1;
-- name: ReduceConsumerGroupCount :exec
update consumer_groups set consumers_count = consumers_count - 1, last_updated_at=now() where id=$1;
-- name: DeleteConsumerGroup :exec
delete from consumer_groups where id=$1;