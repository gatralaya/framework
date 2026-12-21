# Messages

The Messages module lets a user send a text message to another user.

## Send a message

1. Open the send message endpoint.
2. Search for the recipient by email, then choose from the list.
3. Enter the message body.
4. Send the message.

The message is stored in the sender database with initial status `pending`. After the background process finishes, the status becomes `delivered`.

## Read messages

1. Open the received messages list.
2. Select an unread message.
3. Mark it as read.

The sender sees the read status after the background process finishes.

## Delivery status

- `pending`: the message is being processed.
- `delivered`: the message reached the recipient.
- `failed`: delivery failed and can be retried.