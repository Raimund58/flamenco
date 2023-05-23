---
title: Jobs, Tasks, and Commands
weight: 5
---

TODO: write about the pipeline from job submission to command execution.

## Job Statuses

The following table shows the meaning of the different job statuses:

| Status                    | Meaning | Possible next status |
| ------------------------- | ------- | ----------- |
| `under-construction`      | Preparing job for execution | `queued`, `active` |
| `queued`                  | Ready to be assigned to an available workers | `active`, `canceled` |
| `active`                  | Tasks assigned to workers for execution | `completed`,  `canceled`, `failed` |
| `completed`               | All tasks executed successfully | `requeued` |
| `failed`                  | Execution of one or more tasks failed after multiple retries by different workers | `???`, `???` |
| `cancel-requested`        | Request for job cancellation raised by user | `canceled` |
| `canceled`                | Canceled by the user, job terminated immediately on all workers | `requeued` |
| `requeueing`              | Request for requeueing of job raised by user | `???`, `???` |
| `archiving`               | Archiving job details | `???`, `???` |
| `archived`                | Job details archived in history for future reference | `???`, `???` |
| `paused`                  | Not yet implemented | |

## Task Statuses

The following table shows the meaning of the different task statuses:

| Status        | Meaning | Possible next status |
| ------------- | ------- | ----------- |
| `queued`      | Ready to be assigned to an available Worker | `active`, `canceled` |
| `active`      | Assigned to a worker for execution | `completed`, `canceled`, `failed`, `soft-failed` |
| `completed`   | Worker executed the task succesfully | `requeued` |
| `soft-failed` | Same as `queued`, but has been failed by a worker in an earlier execution | `completed`, `failed`, `canceled` |
| `failed`      | Execution failed after multiple retries by different workers | `requeued` |
| `canceled`    | Canceled by the user, task terminated immediately | `requeued` |
| `paused`      | Not yet implemented | |
