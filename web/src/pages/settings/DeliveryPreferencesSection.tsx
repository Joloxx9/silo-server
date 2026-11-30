import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { v2, type V2Result } from "@/api/v2/request";
import {
  captureNotificationAuthority,
  notificationScope,
  requireNotificationAuthority,
} from "@/api/v2/notifications";
import { SettingsGroup } from "@/components/settings/SettingsGroup";
import { Switch } from "@/components/ui/switch";
import { toast } from "sonner";
import { useNewsletterText } from "@/lib/newsletterText";
import {
  useEmailNotificationPreferences,
  useUpdateEmailNotificationPreferences,
} from "@/hooks/queries/notifications";
import { useNotificationCapability } from "@/hooks/queries/notificationWebhooks";

type Preferences = V2Result<"GET /api/v2/notifications/delivery-preferences">;

export function DeliveryPreferencesSection() {
  const tx = useNewsletterText();
  const authority = captureNotificationAuthority();
  const scope = notificationScope(authority);
  const key = ["notification-delivery-preferences", scope];
  const client = useQueryClient();
  const capability = useQuery({
    queryKey: ["newsletter-capability", scope],
    queryFn: () =>
      v2("GET /api/v2/notifications/newsletter/capability", { profileContext: authority }),
    retry: false,
  });
  const channels = useNotificationCapability();
  const emailCap = channels.data?.email;
  const emailAvailable = emailCap?.available ?? false;
  const emailPrefs = useEmailNotificationPreferences(capability.data?.preferences === true);
  const updateEmail = useUpdateEmailNotificationPreferences();
  const query = useQuery({
    queryKey: key,
    enabled: capability.data?.preferences === true,
    queryFn: async () => {
      requireNotificationAuthority(authority);
      const result = await v2("GET /api/v2/notifications/delivery-preferences", {
        profileContext: authority,
      });
      requireNotificationAuthority(authority);
      return result;
    },
  });
  const save = useMutation({
    mutationFn: async (body: Preferences) => {
      requireNotificationAuthority(authority);
      const result = await v2("PUT /api/v2/notifications/delivery-preferences", {
        body,
        profileContext: authority,
        retryAuthentication: false,
      });
      requireNotificationAuthority(authority);
      return result;
    },
    onSuccess: (result) => client.setQueryData(key, result),
    onError: (error) => toast.error(error.message),
  });
  if (!capability.data?.preferences) return null;
  if (query.isError)
    return (
      <p role="alert" className="text-sm">
        {tx("Could not load delivery preferences.")}{" "}
        <button onClick={() => void query.refetch()}>{tx("Retry")}</button>
      </p>
    );
  const prefs = query.data;
  if (!prefs)
    return <p className="text-muted-foreground text-sm">{tx("Loading delivery preferences…")}</p>;
  const hasAddress = (emailPrefs.data?.custom_email ?? "") !== "";
  const busy = save.isPending || updateEmail.isPending;
  // The content toggles choose what the newsletter contains, so they are
  // inactive while the newsletter is off.
  const newsletterOff = prefs.newsletter === "off" || !hasAddress;
  // The notification email mode packs two choices: the instant arrival email
  // (per_episode) and the daily summary (daily_digest).
  const mode = emailPrefs.data?.mode ?? "off";
  const instant = mode === "per_episode" || mode === "per_episode_and_digest";
  const digest = mode === "daily_digest" || mode === "per_episode_and_digest";
  const setEmail = (nextInstant: boolean, nextDigest: boolean) =>
    updateEmail.mutate({
      mode:
        nextInstant && nextDigest
          ? "per_episode_and_digest"
          : nextInstant
            ? "per_episode"
            : nextDigest
              ? "daily_digest"
              : "off",
    });
  const digestHour = String(emailCap?.digest_hour ?? 8).padStart(2, "0");
  const emailSwitch = (
    label: string,
    hint: string,
    checked: boolean,
    onChange: (value: boolean) => void,
  ) => (
    <div className="flex items-center justify-between gap-3">
      <div>
        <div
          className={
            hasAddress ? "text-sm font-medium" : "text-muted-foreground text-sm font-medium"
          }
        >
          {tx(label)}
        </div>
        <div className="text-muted-foreground text-xs">{hint}</div>
      </div>
      <Switch
        aria-label={tx(label)}
        checked={checked}
        disabled={busy || !hasAddress}
        onCheckedChange={onChange}
      />
    </div>
  );
  const update = (patch: Partial<Preferences>) => save.mutate({ ...prefs, ...patch });
  const toggle = (
    field:
      | "push"
      | "push_episodes"
      | "push_requests"
      | "push_other"
      | "movies"
      | "episodes"
      | "personal"
      | "popular",
    label: string,
    inactive = false,
    style: "main" | "plain" | "nested" = "plain",
  ) => (
    <div key={field} className="flex items-center justify-between gap-3">
      <div
        className={[
          "text-sm",
          style === "main" && "font-medium",
          style === "nested" && "ps-4",
          inactive && "text-muted-foreground",
        ]
          .filter(Boolean)
          .join(" ")}
      >
        {tx(label)}
      </div>
      <Switch
        aria-label={tx(label)}
        checked={prefs[field]}
        disabled={save.isPending || inactive}
        onCheckedChange={(value) => update({ [field]: value })}
      />
    </div>
  );
  return (
    <>
      <SettingsGroup
        title={tx("Push preferences")}
        description={tx(
          "Shared across your devices. Each device also needs permission from its operating system.",
        )}
      >
        {toggle("push", "Receive push notifications", false, "main")}
        {toggle("push_episodes", "New episodes of shows you follow")}
        {toggle("push_requests", "Updates to your requests")}
        {toggle("push_other", "Other notifications")}
      </SettingsGroup>
      <SettingsGroup
        title={tx("Emails")}
        description={tx(
          "Sent to your verified notification email address below. Only titles available to this profile are included.",
        )}
      >
        {!capability.data.available && (
          <p className="text-muted-foreground text-xs">
            {tx("The newsletter is currently unavailable. Your choices are kept.")}
          </p>
        )}
        {!hasAddress && (
          <p className="text-muted-foreground text-xs">
            {tx("Add and verify an email address below to turn these on.")}
          </p>
        )}
        {emailSwitch(
          "Weekly newsletter",
          tx("New movies and episodes from the week, with your viewing summary."),
          prefs.newsletter !== "off" && hasAddress,
          (value) => update({ newsletter: value ? "weekly" : "off" }),
        )}
        {toggle("movies", "New movies", newsletterOff, "nested")}
        {toggle("episodes", "New episodes", newsletterOff, "nested")}
        {toggle("personal", "My viewing summary", newsletterOff, "nested")}
        {toggle("popular", "Popular titles", newsletterOff, "nested")}
        {emailAvailable &&
          emailSwitch(
            "When a title from your watchlist or request arrives",
            tx("An email right away when it reaches the library."),
            instant && hasAddress,
            (value) => setEmail(value, digest),
          )}
        {emailAvailable &&
          emailSwitch(
            "Daily summary",
            tx("Everything from your notifications in one email, around {hour}:00 server time.", {
              hour: digestHour,
            }),
            digest && hasAddress,
            (value) => setEmail(instant, value),
          )}
        <p className="text-muted-foreground text-xs">
          {tx(
            "Send times and newsletter design are set by the administrator. You can unsubscribe at any time.",
          )}
        </p>
      </SettingsGroup>
    </>
  );
}
