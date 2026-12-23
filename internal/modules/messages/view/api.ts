import type { MessageSent, MessageReceived, SentListResponse, ReceivedListResponse } from "./types";

async function request(path: string, opts: RequestInit = {}) {
  const res = await fetch(path, {
    ...opts,
    headers: { "Content-Type": "application/json", ...opts.headers },
    credentials: "include",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "permintaan gagal");
  return data;
}

function base(username: string) {
  return `/${username}/api/messages`;
}

export type UserSearchResult = { id: string; email: string; display_name?: string };

export async function searchUsers(username: string, query: string): Promise<{ users: UserSearchResult[] }> {
  return request(`${base(username)}/users?q=${encodeURIComponent(query)}`, { method: "GET" }) as Promise<{ users: UserSearchResult[] }>;
}

export async function listSent(username: string): Promise<SentListResponse> {
  return request(`${base(username)}/sent`, { method: "GET" }) as Promise<SentListResponse>;
}

export async function listReceived(username: string): Promise<ReceivedListResponse> {
  return request(`${base(username)}/received`, { method: "GET" }) as Promise<ReceivedListResponse>;
}

export async function searchMessages(username: string, query: string): Promise<{ sent: MessageSent[]; received: MessageReceived[] }> {
  return request(`${base(username)}/search?q=${encodeURIComponent(query)}`, { method: "GET" }) as Promise<{ sent: MessageSent[]; received: MessageReceived[] }>;
}

export async function unreadCount(username: string): Promise<{ count: number }> {
  return request(`${base(username)}/unread-count`, { method: "GET" }) as Promise<{ count: number }>;
}

export async function sendMessage(username: string, recipient: string, body: string): Promise<{ message: MessageSent }> {
  return request(base(username), {
    method: "POST",
    body: JSON.stringify({ recipient, body }),
  }) as Promise<{ message: MessageSent }>;
}

export async function markRead(username: string, id: string): Promise<void> {
  await request(`${base(username)}/${encodeURIComponent(id)}/read`, { method: "POST" });
}

export async function retryMessage(username: string, id: string): Promise<void> {
  await request(`${base(username)}/${encodeURIComponent(id)}/retry`, { method: "POST" });
}