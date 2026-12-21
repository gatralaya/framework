export type MessageSent = {
  id: string;
  recipient_user_id: string;
  recipient_email?: string;
  body: string;
  sent_at: string;
  delivery_status: "pending" | "delivered" | "failed";
  read_at?: string;
};

export type MessageReceived = {
  id: string;
  sender_user_id: string;
  sender_email?: string;
  body: string;
  received_at: string;
  read_at?: string;
};

export type SentListResponse = {
  messages: MessageSent[];
  next_cursor?: string;
};

export type ReceivedListResponse = {
  messages: MessageReceived[];
  next_cursor?: string;
};