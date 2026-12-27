# 3. The queue: PostgreSQL, or Redis when it is enabled

By default, workers take the due recipients from PostgreSQL with `FOR UPDATE SKIP LOCKED`. When `POSTIER_REDIS_URL` is set, the queue lives in Redis instead, which takes this load off PostgreSQL.

In both cases PostgreSQL holds the emails and their statuses. Redis only holds ids and dates. An email is written to PostgreSQL first, then queued. A periodic sweep queues again whatever is due in PostgreSQL and missing from Redis. So losing Redis delays emails and never loses them, and Redis can be turned on or off without a migration.

A worker reads the status in PostgreSQL before it sends: an id queued twice is sent once.
