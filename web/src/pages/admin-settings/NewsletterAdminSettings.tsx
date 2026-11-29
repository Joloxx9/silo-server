import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { v2, type V2Result } from "@/api/v2/request";
import {
  captureNotificationAuthority,
  notificationScope,
  requireNotificationAuthority,
} from "@/api/v2/notifications";
import { SettingsGroup } from "@/components/settings/SettingsGroup";
import { Switch } from "@/components/ui/switch";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { toast } from "sonner";
import { NewsletterRecipients } from "./NewsletterRecipients";
import { useNewsletterText } from "@/lib/newsletterText";

type Config = V2Result<"GET /api/v2/admin/notifications/newsletter">;

export function NewsletterAdminSettings() {
  return <NewsletterAdminForm key={notificationScope()} />;
}

// The newsletter's look, language and templates are fixed as saved; the
// admin sets only whether it runs, when, and how many titles it carries.
function NewsletterAdminForm() {
  const tx = useNewsletterText();
  const authority = captureNotificationAuthority();
  const query = useQuery({
    queryKey: ["newsletter-settings", notificationScope(authority)],
    queryFn: () => v2("GET /api/v2/admin/notifications/newsletter", { profileContext: authority }),
    retry: false,
  });
  const [draft, setDraft] = useState<Config>();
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
      toast.success(tx("Newsletter settings saved"));
    },
    onError: (e) => toast.error(e.message),
  });
  if (query.isError)
    return (
      <SettingsGroup title={tx("Newsletter")}>
        <p role="alert">{tx("Could not load newsletter settings.")}</p>
        <Button onClick={() => void query.refetch()}>{tx("Retry")}</Button>
      </SettingsGroup>
    );
  if (!config) return null;
  const change = (content: Partial<Config["content"]>) =>
    setDraft({ ...config, content: { ...config.content, ...content } });
  const schedule = config.content.schedule;
  const recap = config.content.recap;
  return (
    <SettingsGroup
      title={tx("Newsletter")}
      description={tx(
        "Built into Silo. Uses the shared outgoing-mail settings. Each profile chooses whether to subscribe and verifies its own address.",
      )}
    >
      <fieldset disabled={save.isPending} className="space-y-4">
        <label className="flex items-center justify-between">
          {tx("Enable the newsletter")}
          <Switch
            checked={config.enabled}
            onCheckedChange={(enabled) => setDraft({ ...config, enabled })}
          />
        </label>
        <label className="flex items-center justify-between">
          {tx("Pause scheduled delivery")}
          <Switch
            checked={config.content.delivery.paused}
            onCheckedChange={(paused) =>
              change({ delivery: { ...config.content.delivery, paused } })
            }
          />
        </label>
        <div className="grid gap-4 sm:grid-cols-2">
          <label>
            {tx("Newsletter day")}
            <select
              className="bg-background block w-full rounded border p-2"
              value={schedule.weekly_day}
              onChange={(e) =>
                change({ schedule: { ...schedule, weekly_day: Number(e.target.value) } })
              }
            >
              {["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"].map(
                (day, i) => (
                  <option key={day} value={i}>
                    {tx(day)}
                  </option>
                ),
              )}
            </select>
          </label>
          <label>
            {tx("Weekly newsletter time")}
            <Input
              type="time"
              value={`${String(schedule.weekly_hour).padStart(2, "0")}:${String(schedule.weekly_minute).padStart(2, "0")}`}
              onChange={(e) => {
                const [weekly_hour = 0, weekly_minute = 0] = e.target.value.split(":").map(Number);
                change({ schedule: { ...schedule, weekly_hour, weekly_minute } });
              }}
            />
          </label>
          <label>
            {tx("Timezone")}
            <Input
              value={schedule.timezone}
              placeholder="Europe/Warsaw"
              onChange={(e) => change({ schedule: { ...schedule, timezone: e.target.value } })}
            />
          </label>
          {(
            [
              ["max_movies", "Movies per email"],
              ["max_shows", "Shows per email"],
            ] as const
          ).map(([field, label]) => (
            <label key={field}>
              {tx(label)}
              <Input
                type="number"
                min={1}
                max={500}
                value={config.content.delivery[field]}
                onChange={(e) =>
                  change({
                    delivery: { ...config.content.delivery, [field]: Number(e.target.value) },
                  })
                }
              />
            </label>
          ))}
          <label>
            {tx("Minimum viewers per title")}
            <Input
              type="number"
              min={1}
              max={100}
              value={recap.popular_min_viewers}
              onChange={(e) =>
                change({ recap: { ...recap, popular_min_viewers: Number(e.target.value) } })
              }
            />
            <span className="text-muted-foreground text-xs">
              {tx(
                "Viewers are profiles. With 1, everyone sees titles that only one profile watched.",
              )}
            </span>
          </label>
        </div>
        <Button disabled={save.isPending} onClick={() => save.mutate()}>
          {tx("Save newsletter settings")}
        </Button>
      </fieldset>
      <NewsletterRecipients config={config} authority={authority} />
    </SettingsGroup>
  );
}
