# 4. One SMTP transaction per recipient

An email for three people is sent three times, once per recipient, with the same content.

- Each copy has its own bounce address, so a late bounce names its recipient without guessing.
- Each recipient has its own status and its own retries.
- Bcc needs no special care: nobody receives the address of another.

It costs bandwidth for large recipient lists. Transactional emails rarely have any.

A crash between the answer of the remote server and the commit in PostgreSQL sends the message again. SMTP offers no way to avoid it. The Message-ID stays the same, which lets most mail servers drop the copy.
