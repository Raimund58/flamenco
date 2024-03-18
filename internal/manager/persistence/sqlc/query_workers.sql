
-- Worker queries
--

-- name: FetchWorker :one
-- FetchWorker only returns the worker if it wasn't soft-deleted.
SELECT * FROM workers WHERE workers.uuid = @uuid and deleted_at is NULL;

-- name: FetchWorkerUnconditional :one
-- FetchWorkerUnconditional ignores soft-deletion status and just returns the worker.
SELECT * FROM workers WHERE workers.uuid = @uuid;

-- name: FetchWorkerTags :many
SELECT worker_tags.*
FROM workers
LEFT JOIN worker_tag_membership memb ON (memb.worker_id = workers.id)
LEFT JOIN worker_tags ON (memb.worker_tag_id = worker_tags.id)
WHERE workers.uuid = @uuid;
