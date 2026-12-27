# 2. PostgreSQL holds the truth

Postier needs PostgreSQL 16 or later, and nothing else.

An accepted email must survive a crash, and its status, its event and its notifications must change together. One transactional database gives this. SQLite would add a second engine to test and limit Postier to one replica.

Secrets (DKIM keys, relay passwords, webhook secrets) are encrypted by Postier with a key from its environment, so that a copy of the database is not enough to use them.
