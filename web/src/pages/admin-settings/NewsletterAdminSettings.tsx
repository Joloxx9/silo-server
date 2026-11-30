import { useId, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { v2, type V2Result } from "@/api/v2/request";
import {
  captureNotificationAuthority,
  notificationScope,
  requireNotificationAuthority,
} from "@/api/v2/notifications";
import { SettingsGroup } from "@/components/settings/SettingsGroup";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { toast } from "sonner";
import { FieldGroup } from "./FieldGroup";
import { SettingField, SettingFieldRow, SETTINGS_CONTROL_WIDTH } from "./SettingField";
import { NewsletterRecipients } from "./NewsletterRecipients";
import { useNewsletterText } from "@/lib/newsletterText";
import { cn } from "@/lib/utils";

type Config = V2Result<"GET /api/v2/admin/notifications/newsletter">;

const DAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

export function NewsletterAdminSettings() {
  return <NewsletterAdminForm key={notificationScope()} />;
}

// The newsletter's look, language and templates are fixed as saved; the
// admin sets only whether it runs, when, and how many titles it carries.
function NewsletterAdminForm() {
  const tx = useNewsletterText();
  const timeId = useId();
  const authority = captureNotificationAuthority();
  const query = useQuery({
    queryKey: ["newsletter-settings", notificationScope(authority)],
    queryFn: () => v2("GET /api/v2/admin/notifications/newsletter", { profileContext: authority }),
    retry: false,
  });
  const [draft, setDraft] = useState<Config>();
  const [saved, setSaved] = useState<Config>();
  const config = draft ?? query.data;
  const save = useMutation({
    mutationFn: async () => {
      requireNotificationAuthority(authority);
      const result = await v2("PUT /api/v2/admin/notifications/newsletter", {
        body: config!,
        profileContext: authority,
        retryAuthentication: false,
      });
      requireNotificationAuthority(authority);
      return result;
    },
    onSuccess: (result) => {
      setDraft(result);
      setSaved(result);
      toast.success(tx("Newsletter settings saved"));
    },
    onError: (e) => toast.error(e.message),
  });
  if (query.isError)
    return (
      <SettingsGroup title={tx("Newsletter")}>
        <p role="alert" className="text-sm">
          {tx("Could not load newsletter settings.")}
        </p>
        <Button variant="outline" size="sm" onClick={() => void query.refetch()}>
          {tx("Retry")}
        </Button>
      </SettingsGroup>
    );
  if (!config) return null;
  const change = (content: Partial<Config["content"]>) =>
    setDraft({ ...config, content: { ...config.content, ...content } });
  const schedule = config.content.schedule;
  const recap = config.content.recap;
  const delivery = config.content.delivery;
  const whole = (value: string) => Math.max(0, Math.trunc(Number(value) || 0));
  return (
    <div className="space-y-6">
      <FieldGroup
        label={tx("Newsletter")}
        description={tx(
          "Built into Silo. Uses the shared outgoing-mail settings. Each profile chooses whether to subscribe and verifies its own address.",
        )}
        dirty={draft !== undefined && JSON.stringify(draft) !== JSON.stringify(saved ?? query.data)}
        actions={
          <Button size="sm" disabled={save.isPending} onClick={() => save.mutate()}>
            {tx("Save newsletter settings")}
          </Button>
        }
      >
        <SettingField
          label={tx("Enable the newsletter")}
          type="toggle"
          value={String(config.enabled)}
          disabled={save.isPending}
          onChange={(v) => setDraft({ ...config, enabled: v === "true" })}
        />
        <SettingField
          label={tx("Pause scheduled delivery")}
          type="toggle"
          value={String(delivery.paused)}
          disabled={save.isPending}
          onChange={(v) => change({ delivery: { ...delivery, paused: v === "true" } })}
        />
        <SettingField
          label={tx("Newsletter day")}
          type="select"
          value={String(schedule.weekly_day)}
          options={DAYS.map((day, i) => ({ value: String(i), label: tx(day) }))}
          disabled={save.isPending}
          onChange={(v) => change({ schedule: { ...schedule, weekly_day: Number(v) } })}
        />
        <SettingFieldRow label={tx("Weekly newsletter time")} htmlFor={timeId}>
          <Input
            id={timeId}
            type="time"
            className={cn("border-muted-foreground/25", SETTINGS_CONTROL_WIDTH)}
            disabled={save.isPending}
            value={`${String(schedule.weekly_hour).padStart(2, "0")}:${String(schedule.weekly_minute).padStart(2, "0")}`}
            onChange={(e) => {
              const [weekly_hour = 0, weekly_minute = 0] = e.target.value.split(":").map(Number);
              change({ schedule: { ...schedule, weekly_hour, weekly_minute } });
            }}
          />
        </SettingFieldRow>
        <SettingField
          label={tx("Timezone")}
          hint="Europe/Warsaw"
          dir="ltr"
          value={schedule.timezone}
          disabled={save.isPending}
          onChange={(v) => change({ schedule: { ...schedule, timezone: v } })}
        />
        <SettingField
          label={tx("Movies per email")}
          type="number"
          value={String(delivery.max_movies)}
          disabled={save.isPending}
          onChange={(v) => change({ delivery: { ...delivery, max_movies: whole(v) } })}
        />
        <SettingField
          label={tx("Shows per email")}
          type="number"
          value={String(delivery.max_shows)}
          disabled={save.isPending}
          onChange={(v) => change({ delivery: { ...delivery, max_shows: whole(v) } })}
        />
        <SettingField
          label={tx("Minimum viewers per title")}
          description={tx(
            "Viewers are profiles. With 1, everyone sees titles that only one profile watched.",
          )}
          type="number"
          value={String(recap.popular_min_viewers)}
          disabled={save.isPending}
          onChange={(v) => change({ recap: { ...recap, popular_min_viewers: whole(v) } })}
        />
      </FieldGroup>
      <NewsletterRecipients config={config} authority={authority} />
    </div>
  );
}
