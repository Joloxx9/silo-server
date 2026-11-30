import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { v2, type V2Result } from "@/api/v2/request";
import {
  type captureNotificationAuthority,
  notificationScope,
  requireNotificationAuthority,
} from "@/api/v2/notifications";
import { Switch } from "@/components/ui/switch";
import { Button } from "@/components/ui/button";
import { toast } from "sonner";
import { useNewsletterText } from "@/lib/newsletterText";
import { FieldGroup } from "./FieldGroup";
import { SettingField, SETTINGS_BUTTON } from "./SettingField";

type Config = V2Result<"GET /api/v2/admin/notifications/newsletter">;
type Authority = ReturnType<typeof captureNotificationAuthority>;

// The select value for "the signed-in profile"; a Select item cannot be empty.
const ME = "me";

// NewsletterRecipients lists every profile with its email choices, which the
// admin can change, and sends a test of each email built from one profile's
// real catalog access, notifications and history.
export function NewsletterRecipients({
  config,
  authority,
}: {
  config: Config;
  authority: Authority;
}) {
  const tx = useNewsletterText();
  const recipients = useQuery({
    queryKey: ["newsletter-recipients", notificationScope(authority)],
    queryFn: () =>
      v2("GET /api/v2/admin/notifications/newsletter/recipients", { profileContext: authority }),
    retry: false,
  });
  // "" means the signed-in profile; otherwise "<user_id>:<profile_id>".
  const [target, setTarget] = useState("");
  const [email, setEmail] = useState("");
  const [html, setHtml] = useState<string>();
  const [width, setWidth] = useState(680);
  const [kind, setKind] = useState<"weekly" | "digest" | "arrivals">("weekly");
  const run = useMutation({
    mutationFn: async (send: boolean) => {
      requireNotificationAuthority(authority);
      const [user, ...profile] = target.split(":");
      const result = await v2("POST /api/v2/admin/notifications/newsletter/test", {
        body: {
          settings: config,
          mode: kind,
          ...(target ? { user_id: Number(user), profile_id: profile.join(":") } : {}),
          ...(send ? { email: email.trim() } : {}),
        },
        profileContext: authority,
        retryAuthentication: false,
      });
      requireNotificationAuthority(authority);
      return result;
    },
    onSuccess: (result) => {
      if (result.empty) {
        setHtml(undefined);
        toast.info(tx("There is nothing to put in this email yet, so no email."));
        return;
      }
      setHtml(result.html);
      if (result.sent) toast.success(tx("Test email sent to {email}", { email: email.trim() }));
    },
    onError: (e) => toast.error(e.message),
  });
  const items = recipients.data?.items ?? [];
  return (
    <>
      <FieldGroup
        label={tx("Send a test email")}
        description={tx(
          "Builds the email one profile would get, from real titles and that profile's watchlist, requests, notifications and history. The newsletter covers the last week, the daily summary the last day, and the watchlist and request email the latest arrivals of the last month. Sending a test does not change anyone's schedule.",
        )}
      >
        <SettingField
          label={tx("Email type")}
          type="select"
          value={kind}
          options={[
            { value: "weekly", label: tx("Weekly newsletter") },
            { value: "arrivals", label: tx("When a title from your watchlist or request arrives") },
            { value: "digest", label: tx("Daily summary") },
          ]}
          onChange={(v) => setKind(v as typeof kind)}
        />
        <SettingField
          label={tx("Build it for")}
          type="select"
          value={target || ME}
          options={[
            { value: ME, label: tx("Me") },
            ...items.map((r) => ({
              value: `${r.user_id}:${r.profile_id}`,
              label: `${r.profile_name || r.profile_id}${r.email ? ` (${r.email})` : ""}`,
            })),
          ]}
          onChange={(v) => {
            const next = v === ME ? "" : v;
            setTarget(next);
            const picked = items.find((r) => `${r.user_id}:${r.profile_id}` === next);
            if (picked?.email) setEmail(picked.email);
          }}
        />
        <SettingField
          label={tx("Send to")}
          hint="name@example.com"
          dir="ltr"
          value={email}
          onChange={setEmail}
        />
        <div className="flex flex-wrap justify-end gap-2 py-3.5">
          <Button
            variant="outline"
            size="sm"
            className={SETTINGS_BUTTON}
            disabled={run.isPending}
            onClick={() => run.mutate(false)}
          >
            {tx("Preview with real data")}
          </Button>
          <Button
            size="sm"
            disabled={run.isPending || !email.trim()}
            onClick={() => run.mutate(true)}
          >
            {tx("Send test")}
          </Button>
        </div>
        {html && (
          <div className="space-y-2 py-3.5">
            <div className="flex items-center gap-2 text-sm">
              <span className="text-muted-foreground">{tx("Preview width")}</span>
              {(
                [
                  [680, "Desktop"],
                  [380, "Phone"],
                ] as const
              ).map(([w, label]) => (
                <Button
                  key={w}
                  size="sm"
                  variant={width === w ? "default" : "outline"}
                  onClick={() => setWidth(w)}
                >
                  {tx(label)}
                </Button>
              ))}
            </div>
            <iframe
              title={tx("Newsletter test preview")}
              sandbox=""
              srcDoc={html}
              style={{ maxWidth: width }}
              className="h-[48rem] w-full rounded-md border"
            />
          </div>
        )}
      </FieldGroup>
      <FieldGroup
        label={tx("Profiles ({total}), with an address: {n}", {
          total: items.length,
          n: items.filter((r) => r.email).length,
        })}
        description={tx(
          "Every profile on the server and what it gets by email. Each profile adds and verifies its own address; once it has one, you can change its choices here. Child profiles cannot receive email.",
        )}
      >
        {recipients.isError && (
          <p role="alert" className="py-3.5 text-sm">
            {tx("Could not load recipients.")}
          </p>
        )}
        {items.map((r) => (
          <RecipientRow
            // Remount after a save so the row starts from the saved choices.
            key={`${r.user_id}:${r.profile_id}:${r.email}:${r.newsletter}:${r.email_mode}`}
            recipient={r}
            authority={authority}
            onSaved={() => void recipients.refetch()}
          />
        ))}
      </FieldGroup>
    </>
  );
}

type Recipient = V2Result<"GET /api/v2/admin/notifications/newsletter/recipients">["items"][number];

function RecipientRow({
  recipient: r,
  authority,
  onSaved,
}: {
  recipient: Recipient;
  authority: Authority;
  onSaved: () => void;
}) {
  const tx = useNewsletterText();
  const savedInstant = r.email_mode === "per_episode" || r.email_mode === "per_episode_and_digest";
  const savedDigest = r.email_mode === "daily_digest" || r.email_mode === "per_episode_and_digest";
  const [newsletter, setNewsletter] = useState(r.newsletter !== "off");
  const [instant, setInstant] = useState(savedInstant);
  const [digest, setDigest] = useState(savedDigest);
  const dirty =
    newsletter !== (r.newsletter !== "off") || instant !== savedInstant || digest !== savedDigest;
  const save = useMutation({
    mutationFn: async () => {
      requireNotificationAuthority(authority);
      await v2("PUT /api/v2/admin/notifications/newsletter/recipients/{user_id}/{profile_id}", {
        path: { user_id: r.user_id, profile_id: r.profile_id },
        body: {
          newsletter: newsletter ? "weekly" : "off",
          email_mode:
            instant && digest
              ? "per_episode_and_digest"
              : instant
                ? "per_episode"
                : digest
                  ? "daily_digest"
                  : "off",
        },
        profileContext: authority,
        retryAuthentication: false,
      });
      requireNotificationAuthority(authority);
    },
    onSuccess: () => {
      toast.success(tx("Saved {name}", { name: r.profile_name || r.profile_id }));
      onSaved();
    },
    onError: (e) => toast.error(e.message),
  });
  // Only the profile sets and verifies its address; the admin changes its
  // choices once it has one.
  const locked = !r.email || r.is_child;
  const choice = (label: string, checked: boolean, set: (value: boolean) => void) => (
    <div className="flex items-center justify-between gap-3">
      <div className={locked ? "text-muted-foreground text-sm" : "text-sm"}>{tx(label)}</div>
      <Switch
        aria-label={tx(label)}
        checked={checked && !locked}
        disabled={locked}
        onCheckedChange={set}
      />
    </div>
  );
  const [open, setOpen] = useState(() => rememberedOpen(r) ?? (!!r.email && !r.is_child));
  const summary = r.is_child
    ? tx("Child profile")
    : r.email
      ? `${r.email} · ${
          [
            r.newsletter !== "off" && tx("Newsletter"),
            savedInstant && tx("Watchlist and requests"),
            savedDigest && tx("Daily summary"),
          ]
            .filter(Boolean)
            .join(", ") || tx("Nothing")
        }`
      : tx("No verified address");
  return (
    <details
      className="border-border/60 border-b py-3.5 last:border-b-0"
      open={open}
      onToggle={(e) => {
        const next = e.currentTarget.open;
        setOpen(next);
        rememberOpen(r, next);
      }}
    >
      <summary className="flex cursor-pointer flex-wrap items-baseline gap-x-2">
        <span className="text-sm font-medium">{r.profile_name || r.profile_id}</span>
        {r.account && <span className="text-muted-foreground text-[0.8125rem]">{r.account}</span>}
        <span className="text-muted-foreground min-w-0 truncate text-[0.8125rem]">{summary}</span>
        <span className="text-muted-foreground ms-auto text-[0.8125rem]">
          {tx("Last email")}:{" "}
          {r.last_sent_at ? new Date(r.last_sent_at).toLocaleString() : tx("Never")}
        </span>
      </summary>
      <div className="mt-3 space-y-3 ps-4">
        {choice("Weekly newsletter", newsletter, setNewsletter)}
        {choice("When a title from your watchlist or request arrives", instant, setInstant)}
        {choice("Daily summary", digest, setDigest)}
      </div>
      {r.is_child ? (
        <p className="text-muted-foreground mt-2 ps-4 text-[0.8125rem]">
          {tx("Child profiles cannot receive email.")}
        </p>
      ) : (
        !r.email && (
          <p className="text-muted-foreground mt-2 ps-4 text-[0.8125rem]">
            {tx(
              "The profile adds and verifies its email address in its own notification settings.",
            )}
          </p>
        )
      )}
      {!locked && (
        <Button
          size="sm"
          className="ms-4 mt-3"
          disabled={!dirty || save.isPending}
          onClick={() => save.mutate()}
        >
          {tx("Save")}
        </Button>
      )}
    </details>
  );
}

// Which profile rows the admin collapsed or expanded, per browser. A missing
// or blocked store falls back to the default.
const openKey = "silo.newsletter.recipientOpen";

function rememberedOpen(r: Recipient): boolean | undefined {
  try {
    const saved = JSON.parse(localStorage.getItem(openKey) ?? "{}") as Record<string, boolean>;
    return saved[`${r.user_id}:${r.profile_id}`];
  } catch {
    return undefined;
  }
}

function rememberOpen(r: Recipient, open: boolean) {
  try {
    const saved = JSON.parse(localStorage.getItem(openKey) ?? "{}") as Record<string, boolean>;
    saved[`${r.user_id}:${r.profile_id}`] = open;
    localStorage.setItem(openKey, JSON.stringify(saved));
  } catch {
    // Remembering is a convenience; the row still works without it.
  }
}
