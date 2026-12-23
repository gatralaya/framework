import { useEffect, useState, type FormEvent } from "react";
import type { SessionUser } from "../../../components/user-menu";
import { t } from "../../../modules/app/view/i18n";
import { Modal } from "../../../components/modal";
import * as api from "./api";
import { MessagesLoadingSkeleton } from "./components/MessagesLoadingSkeleton";
import type { MessageSent, MessageReceived } from "./types";

type Props = { user: SessionUser | null };

function formatTime(value?: string) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString("id-ID", {
    day: "numeric",
    month: "numeric",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function MessagesApp({ user }: Props) {
  // Namespace API memakai email pengguna, bukan display name. Display name
  // hanya untuk label yang tampil di antarmuka.
  const username = user ? `@${user.email}` : "";
  const [recipient, setRecipient] = useState("");
  const [suggestions, setSuggestions] = useState<api.UserSearchResult[]>([]);
  const [body, setBody] = useState("");
  const [sent, setSent] = useState<MessageSent[]>([]);
  const [received, setReceived] = useState<MessageReceived[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [searchResults, setSearchResults] = useState<{ sent: MessageSent[]; received: MessageReceived[] } | null>(null);
  const [searching, setSearching] = useState(false);
  const [tab, setTab] = useState<"send" | "sent" | "received">("received");
  const [selected, setSelected] = useState<
    | { kind: "sent"; message: MessageSent }
    | { kind: "received"; message: MessageReceived }
    | null
  >(null);

  async function load() {
    if (!username) {
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const [s, r] = await Promise.all([api.listSent(username), api.listReceived(username)]);
      setSent(s.messages ?? []);
      const receivedMessages = r.messages ?? [];
      setReceived(receivedMessages);
      const now = new Date().toISOString();
      const unread = receivedMessages.filter((m) => !m.read_at);
      if (unread.length > 0) {
        setReceived(receivedMessages.map((m) => (m.read_at ? m : { ...m, read_at: now })));
        for (const m of unread) {
          void api.markRead(username, m.id).catch(() => {});
        }
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void load();
  }, [username]);

  useEffect(() => {
    const q = searchQuery.trim();
    if (q.length < 2) {
      setSearchResults(null);
      setSearching(false);
      return;
    }
    setSearching(true);
    const timer = window.setTimeout(async () => {
      if (!username) return;
      try {
        const res = await api.searchMessages(username, q);
        setSearchResults({ sent: res.sent ?? [], received: res.received ?? [] });
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
        setSearchResults({ sent: [], received: [] });
      } finally {
        setSearching(false);
      }
    }, 250);
    return () => window.clearTimeout(timer);
  }, [searchQuery, username]);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const to = params.get("to") ?? params.get("recipient");
    const body =
      params.get("body") ??
      params.get("text") ??
      params.get("quote") ??
      params.get("message");
    let draft: { recipient?: string; body?: string } | null = null;
    try {
      const raw = sessionStorage.getItem("messages:draft");
      if (raw) draft = JSON.parse(raw);
    } catch {
      draft = null;
    }
    const recipient = to ?? draft?.recipient;
    const messageBody = body ?? draft?.body;
    if (recipient) {
      setRecipient(recipient);
      setTab("send");
    }
    if (messageBody) {
      setBody(messageBody);
      setTab("send");
    }
    try {
      sessionStorage.removeItem("messages:draft");
    } catch {
      // Abaikan jika storage tidak tersedia.
    }
  }, []);

  async function handleSend(e: FormEvent) {
    e.preventDefault();
    if (!username) return;
    setBusy(true);
    setError("");
    try {
      await api.sendMessage(username, recipient, body);
      setRecipient("");
      setBody("");
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function handleRetry(id: string) {
    if (!username) return;
    try {
      await api.retryMessage(username, id);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }

  function handleConvertToBacklog(m: MessageReceived) {
    if (!username) return;
    const firstLine = m.body.trim().split("\n")[0] ?? "";
    const title = firstLine.slice(0, 120) || t("messages.convert_backlog_title");
    const details = `Dari pesan ${m.sender_email || m.sender_user_id}:\n\n> ${m.body}`;
    try {
      sessionStorage.setItem(
        "tasks:draft",
        JSON.stringify({ title, details }),
      );
    } catch {
      // Abaikan jika storage tidak tersedia.
    }
    window.location.href = window.location.pathname.replace(
      /\/messages$/,
      "/tasks?view=backlog",
    );
  }

  return (
    <div className="space-y-6">
      {error ? <div role="alert" className="text-red-600">{error}</div> : null}

      <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
        <div
          role="tablist"
          aria-label={t("messages.tabs")}
          className="grid w-full grid-cols-2 gap-1 rounded border border-slate-200 bg-slate-100 p-1 dark:border-slate-800 dark:bg-slate-900 sm:inline-flex sm:w-auto"
        >
          <button
            type="button"
            role="tab"
            aria-selected={tab === "received"}
            onClick={() => setTab("received")}
            className={`min-w-0 rounded px-1.5 py-2 text-[11px] font-medium sm:px-3 sm:py-1.5 sm:text-xs ${tab === "received" ? "bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white" : "text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"}`}
          >
            {t("messages.received")} ({received.length})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={tab === "sent"}
            onClick={() => setTab("sent")}
            className={`min-w-0 rounded px-1.5 py-2 text-[11px] font-medium sm:px-3 sm:py-1.5 sm:text-xs ${tab === "sent" ? "bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white" : "text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"}`}
          >
            {t("messages.sent")} ({sent.length})
          </button>
        </div>
        <input
          type="search"
          aria-label={t("messages.search")}
          placeholder={t("messages.search")}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="h-9 min-h-[2.5rem] w-full min-w-0 flex-1 rounded border border-slate-300 bg-white px-3 text-sm text-slate-900 placeholder:text-slate-400 focus:border-sky-500 focus:outline-none focus:ring-1 focus:ring-sky-500 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500 sm:min-h-0"
        />
        <button
          type="button"
          onClick={() => setTab("send")}
          className={`inline-flex h-9 w-full items-center justify-center rounded border border-blue-700 bg-blue-600 px-3 text-sm font-medium text-white sm:w-auto ${tab === "send" ? "ring-2 ring-blue-300" : ""}`}
        >
          {t("messages.send")}
        </button>
      </div>

      <div role="tabpanel">
        {searchQuery.trim().length >= 2 ? (
          searching ? (
            <MessagesLoadingSkeleton />
          ) : (
            <div className="space-y-2">
              {(searchResults?.received ?? []).map((m) => (
                <li
                  key={`r-${m.id}`}
                  className="rounded border border-slate-200 bg-white p-2 cursor-pointer dark:border-slate-800 dark:bg-slate-950 grid grid-cols-1 gap-2 sm:grid-cols-2 sm:gap-4 sm:items-start"
                  onClick={() => setSelected({ kind: "received", message: m })}
                >
                  <div className="col-span-1 sm:col-span-1">
                    <div className="text-xs text-slate-500">{m.sender_email || m.sender_user_id} · Diterima</div>
                    <div className="text-sm">{m.body}</div>
                    <div className="text-xs text-slate-500">
                      {formatTime(m.received_at)} {m.read_at ? `· dibaca ${formatTime(m.read_at as string)}` : ""}
                    </div>
                  </div>
                </li>
              ))}
              {(searchResults?.sent ?? []).map((m) => (
                <li key={`s-${m.id}`} className="rounded border border-slate-200 bg-white p-2 cursor-pointer dark:border-slate-800 dark:bg-slate-950" onClick={() => setSelected({ kind: "sent", message: m })}>
                  <div className="text-xs text-slate-500">{m.recipient_email || m.recipient_user_id} · Terkirim</div>
                  <div className="text-sm">{m.body}</div>
                  <div className="text-xs text-slate-500">
                    {formatTime(m.sent_at)} · {m.delivery_status} {m.read_at ? `· dibaca ${formatTime(m.read_at as string)}` : ""}
                  </div>
                </li>
              ))}
              {!searching && (searchResults?.received?.length ?? 0) + (searchResults?.sent?.length ?? 0) === 0 ? (
                <p className="text-sm text-slate-500">{t("messages.empty")}</p>
              ) : null}
            </div>
          )
        ) : tab === "send" ? (
          <form onSubmit={handleSend} className="space-y-2">
            <input
              className="rounded border border-slate-300 bg-white px-2 py-1 w-full text-slate-900 placeholder:text-slate-400 focus:border-sky-500 focus:outline-none focus:ring-1 focus:ring-sky-500 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500 dark:focus:border-sky-400"
              placeholder={t("messages.recipient")}
              value={recipient}
              onChange={async (e) => {
                const value = e.target.value;
                setRecipient(value);
                if (value.trim().length >= 2 && username) {
                  try {
                    const result = await api.searchUsers(username, value.trim());
                    setSuggestions(result.users ?? []);
                  } catch {
                    setSuggestions([]);
                  }
                } else {
                  setSuggestions([]);
                }
              }}
            />
            {suggestions.length > 0 ? (
              <ul className="rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
                {suggestions.map((user) => (
                  <li key={user.id}>
                    <button
                      type="button"
                      className="w-full text-left px-2 py-1 text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800"
                      onClick={() => {
                        setRecipient(user.email);
                        setSuggestions([]);
                      }}
                    >
                      {user.display_name?.trim() || user.email}
                    </button>
                  </li>
                ))}
              </ul>
            ) : null}
            <textarea
              rows={6}
              className="min-h-[9rem] rounded border border-slate-300 bg-white px-2 py-1 w-full text-slate-900 placeholder:text-slate-400 focus:border-sky-500 focus:outline-none focus:ring-1 focus:ring-sky-500 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500 dark:focus:border-sky-400"
              placeholder={t("messages.body")}
              value={body}
              onChange={(e) => setBody(e.target.value)}
            />
            <div className="flex flex-col gap-2 sm:flex-row">
              <button
                type="submit"
                className="w-full rounded border border-blue-700 bg-blue-600 px-3 py-1 text-xs text-white disabled:opacity-50 sm:w-auto sm:text-sm dark:border-blue-500"
                disabled={busy || !recipient || !body}
              >
                {t("messages.send")}
              </button>
              <button
                type="button"
                className="w-full px-3 py-1 rounded border border-slate-300 text-xs text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800 sm:w-auto sm:text-sm"
                onClick={() => {
                  setRecipient("");
                  setBody("");
                  try {
                    sessionStorage.removeItem("messages:draft");
                  } catch {
                    // Abaikan jika storage tidak tersedia.
                  }
                }}
              >
                {t("messages.cancel")}
              </button>
            </div>
          </form>
        ) : tab === "sent" ? (
          loading ? (
            <MessagesLoadingSkeleton />
          ) : (
            <ul className="space-y-2">
            {sent.map((m) => (
            <li key={m.id} className="rounded border border-slate-200 bg-white p-2 cursor-pointer dark:border-slate-800 dark:bg-slate-950" onClick={() => setSelected({ kind: "sent", message: m })}>
              <div className="text-xs text-slate-500">{m.recipient_email || m.recipient_user_id}</div>
              <div className="text-sm">{m.body}</div>
              <div className="text-xs text-slate-500">
                {formatTime(m.sent_at)} · {m.delivery_status} {m.read_at ? `· dibaca ${formatTime(m.read_at)}` : ""}
              </div>
              {m.delivery_status === "failed" ? (
                <button onClick={() => handleRetry(m.id)} className="text-sm text-blue-600">
                  {t("messages.retry")}
                </button>
              ) : null}
            </li>
          ))}
          </ul>
          )
        ) : (
          loading ? (
            <MessagesLoadingSkeleton />
          ) : (
          <ul className="space-y-2">
            {received.map((m) => (
            <li
              key={m.id}
              className="rounded border border-slate-200 bg-white p-2 cursor-pointer dark:border-slate-800 dark:bg-slate-950 grid grid-cols-1 gap-2 sm:grid-cols-2 sm:gap-4 sm:items-start"
              onClick={() => setSelected({ kind: "received", message: m })}
            >
              <div className="col-span-1 sm:col-span-1">
                <div className="text-xs text-slate-500">{m.sender_email || m.sender_user_id}</div>
                <div className="text-sm">{m.body}</div>
                <div className="text-xs text-slate-500">
                  {formatTime(m.received_at)} {m.read_at ? `· dibaca ${formatTime(m.read_at)}` : ""}
                </div>
              </div>
              <button
                type="button"
                className="mt-1 rounded border border-blue-700 bg-blue-600 px-3 py-1 text-xs text-white sm:w-fit sm:justify-self-end sm:text-sm dark:border-blue-500"
                disabled={false}
                onClick={(e) => {
                  e.stopPropagation();
                  void handleConvertToBacklog(m);
                }}
              >
                {t("messages.convert_backlog")}
              </button>
            </li>
          ))}
          </ul>
          )
        )}
      </div>

      <Modal
        open={!!selected}
        title={t("messages.header")}
        closeLabel={t("app.nav.close")}
        onClose={() => setSelected(null)}
      >
        {selected ? (
          <div className="space-y-2 p-4">
            {selected.kind === "sent" ? (
              <>
                <div className="text-xs text-slate-500">{selected.message.recipient_email || selected.message.recipient_user_id}</div>
                <div className="text-sm">{selected.message.body}</div>
                <div className="text-xs text-slate-500">
                  {formatTime(selected.message.sent_at)} · {selected.message.delivery_status}
                  {selected.message.read_at ? ` · dibaca ${formatTime(selected.message.read_at)}` : ""}
                </div>
              </>
            ) : (
              <>
                <div className="text-xs text-slate-500">{selected.message.sender_email || selected.message.sender_user_id}</div>
                <div className="text-sm">{selected.message.body}</div>
                <div className="text-xs text-slate-500">
                  {formatTime(selected.message.received_at)}
                  {selected.message.read_at ? ` · dibaca ${formatTime(selected.message.read_at)}` : ""}
                </div>
                <button
                  type="button"
                  className="block w-full rounded border border-blue-700 bg-blue-600 px-3 py-1 text-xs text-white sm:inline-block sm:w-auto sm:text-sm dark:border-blue-500"

                  onClick={() => void handleConvertToBacklog(selected.message as MessageReceived)}
                >
                  {t("messages.convert_backlog")}
                </button>
              </>
            )}
          </div>
        ) : null}
      </Modal>
    </div>
  );
}