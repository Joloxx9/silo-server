package newsletter

// designedHTMLTemplate renders the layout chosen on the admin page. It reads
// the layout_rows variable layoutVars builds; the words come from t_*
// variables, so one template serves every language.
const designedHTMLTemplate = `<!doctype html>
<html lang="{{lang}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="{{#is_light}}light{{/is_light}}{{^is_light}}dark{{/is_light}}">
<title>{{header_title}}</title>
<style>
  @media only screen and (max-width: 600px) {
    .half { display: block !important; width: 100% !important; padding: 0 !important; }
    .wrap { padding: 16px 8px !important; }
    .pair-poster { height: 230px !important; }
    .pair-title { height: 42px !important; font-size: 16px !important; line-height: 21px !important; }
    .pick-empty { display: none !important; }
    .pair-small { height: 20px !important; font-size: 14px !important; line-height: 20px !important; }
  }
  a { color: {{accent_color}}; }
  {{^is_light}}u + .body .gmail-screen { background: #000; mix-blend-mode: screen; }
  u + .body .gmail-diff { background: #000; mix-blend-mode: difference; }{{/is_light}}
</style>
</head>
<body class="body" style="margin:0;padding:0;background:{{background_color}};color:{{text_color}};font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;">
<div style="display:none;max-height:0;overflow:hidden;opacity:0;">{{summary}} · {{server_name}}</div>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-color:{{background_color}};background-image:linear-gradient({{background_color}},{{background_color}});">
<tr><td align="center" class="wrap" style="padding:24px 12px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:640px;">

<tr><td style="padding:8px 4px 20px 4px;">
  {{#logo_url}}<img src="{{logo_url}}" alt="{{server_name}}" style="display:block;max-width:240px;max-height:80px;border:0;margin-bottom:14px;">{{/logo_url}}
  {{#show_summary}}<div style="font-size:15px;line-height:1.4;color:{{accent_color}};font-weight:600;">{{date}}</div>{{/show_summary}}
  {{^show_summary}}{{#eyebrow}}<div style="font-size:15px;line-height:1.4;color:{{accent_color}};font-weight:600;">{{eyebrow}}</div>{{/eyebrow}}{{/show_summary}}
  {{#header_title}}<div style="font-size:30px;line-height:1.2;font-weight:700;color:{{text_color}};margin-top:4px;"><span class="gmail-screen"><span class="gmail-diff">{{header_title}}</span></span></div>{{/header_title}}
  <div style="font-size:17px;line-height:1.5;color:{{text_color}};margin-top:14px;"><span class="gmail-screen"><span class="gmail-diff">{{#greeting}}{{greeting}} {{/greeting}}{{#has_items}}{{intro}}{{/has_items}}{{^has_items}}{{t_recap}}{{/has_items}}</span></span></div>
  {{#show_summary}}<div style="font-size:16px;line-height:1.5;color:{{muted_color}};margin-top:6px;"><span class="gmail-screen"><span class="gmail-diff">{{summary}}</span></span></div>{{/show_summary}}
</td></tr>

{{#layout_rows}}
<tr><td style="padding:0 0 8px 0;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="table-layout:fixed;"><tr>
{{#blocks}}<td {{#half}}class="half" width="50%" {{/half}}valign="top" style="padding:{{pad}};">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0">

{{#is_personal}}
<tr><td style="background-image:linear-gradient({{card_color}},{{card_color}});border-radius:14px;padding:20px;">
  <div style="font-size:20px;line-height:1.3;font-weight:700;color:{{text_color}};"><span class="gmail-screen"><span class="gmail-diff">{{#is_daily}}{{t_your_day}}{{/is_daily}}{{^is_daily}}{{t_your_week}}{{/is_daily}}</span></span></div>
  <div style="font-size:15px;line-height:1.4;color:{{muted_color}};margin-top:2px;"><span class="gmail-screen"><span class="gmail-diff">{{recap_period}}</span></span></div>
  {{#personal_has_activity}}
  {{#personal_watch_time}}<div style="font-size:30px;line-height:1.2;font-weight:700;color:{{accent_color}};margin-top:18px;">{{personal_watch_time}}</div>{{/personal_watch_time}}
  <div style="font-size:16px;line-height:1.5;color:{{text_color}};margin-top:4px;"><span class="gmail-screen"><span class="gmail-diff">{{#personal_watch_time}}{{t_watched}} · {{/personal_watch_time}}{{personal_movies}} {{personal_movies_label}} · {{personal_episodes}} {{personal_episodes_label}}</span></span></div>
  {{#personal_top_show}}<div style="border-top:1px solid {{divider_color}};margin-top:18px;padding-top:16px;font-size:14px;line-height:1.4;color:{{muted_color}};"><span class="gmail-screen"><span class="gmail-diff">{{t_top_show}}</span></span></div>
  <div style="font-size:17px;line-height:1.4;color:{{text_color}};margin-top:2px;"><span class="gmail-screen"><span class="gmail-diff"><strong>{{personal_top_show}}</strong> · {{personal_top_show_label}}</span></span></div>{{/personal_top_show}}
  {{#has_personal_recent}}<div style="border-top:1px solid {{divider_color}};margin-top:16px;padding-top:16px;font-size:14px;line-height:1.4;color:{{muted_color}};"><span class="gmail-screen"><span class="gmail-diff">{{t_recently}}</span></span></div>
  {{#personal_recent}}<div style="font-size:16px;line-height:1.4;color:{{text_color}};margin-top:4px;"><span class="gmail-screen"><span class="gmail-diff">{{name}}</span></span></div>{{/personal_recent}}{{/has_personal_recent}}
  {{/personal_has_activity}}
  {{^personal_has_activity}}<div style="font-size:16px;line-height:1.5;color:{{text_color}};margin-top:12px;"><span class="gmail-screen"><span class="gmail-diff">{{#is_daily}}{{t_no_plays_day}}{{/is_daily}}{{^is_daily}}{{t_no_plays_week}}{{/is_daily}}</span></span></div>{{/personal_has_activity}}
</td></tr>
{{/is_personal}}

{{#is_quiet}}
<tr><td style="background-image:linear-gradient({{card_color}},{{card_color}});border-radius:14px;padding:20px;font-size:15px;line-height:1.55;"><span class="gmail-screen"><span class="gmail-diff">{{#is_daily}}{{t_quiet_day}}{{/is_daily}}{{^is_daily}}{{t_quiet_week}}{{/is_daily}}</span></span></td></tr>
{{/is_quiet}}

{{#is_popular}}
<tr><td align="center" style="text-align:center;padding:24px 4px 12px 4px;font-size:22px;line-height:1.3;color:{{text_color}};font-weight:700;"><span class="gmail-screen"><span class="gmail-diff">{{heading}}</span></span></td></tr>
<tr><td style="background-image:linear-gradient({{card_color}},{{card_color}});border-radius:14px;padding:12px 18px;">
  {{#popular}}<div style="font-size:16px;line-height:1.4;padding:6px 0;"><span style="color:{{accent_color}};font-weight:700;">{{rank}}.</span> <span class="gmail-screen"><span class="gmail-diff">{{name}} <span style="color:{{muted_color}};">· {{viewers}} {{viewers_label}}</span></span></span></div>{{/popular}}
</td></tr>
{{/is_popular}}

{{#is_catalog}}
<tr><td align="center" style="text-align:center;padding:24px 4px 12px 4px;font-size:22px;line-height:1.3;color:{{text_color}};font-weight:700;"><span class="gmail-screen"><span class="gmail-diff">{{heading}}</span></span></td></tr>
{{/is_catalog}}

{{#is_list}}{{#items}}
<tr><td style="padding:0 0 10px 0;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-image:linear-gradient({{card_color}},{{card_color}});border-radius:14px;">
<tr>
  {{#poster}}<td width="112" valign="top" style="padding:12px;"><img src="{{poster}}" width="100" alt="" style="display:block;width:100px;border-radius:8px;border:0;"></td>{{/poster}}
  <td valign="top" style="padding:14px 14px 14px {{#poster}}2px{{/poster}}{{^poster}}14px{{/poster}};">
    {{#pick_label}}<div style="margin-bottom:6px;"><span style="display:inline-block;padding:2px 9px;border-radius:999px;background-color:{{accent_color}};background-image:linear-gradient({{accent_color}},{{accent_color}});color:{{accent_text_color}};font-size:11px;font-weight:700;letter-spacing:0.3px;"><span class="gmail-screen"><span class="gmail-diff">{{pick_label}}</span></span></span></div>{{/pick_label}}
    <div style="font-size:17px;font-weight:700;line-height:1.3;"><span class="gmail-screen"><span class="gmail-diff">{{#url}}<a href="{{url}}" style="color:{{text_color}};text-decoration:none;">{{/url}}{{name}}{{#url}}</a>{{/url}}{{#year}} <span style="color:{{muted_color}};font-weight:400;">({{year}})</span>{{/year}}</span></span></div>
    {{#badge}}<div style="font-size:13px;color:{{accent_color}};font-weight:600;margin-top:4px;">{{badge}}</div>{{/badge}}
    {{#detail}}<div style="font-size:13px;color:{{muted_color}};margin-top:4px;"><span class="gmail-screen"><span class="gmail-diff">{{detail}}</span></span></div>{{/detail}}
    {{#has_ratings}}<div style="font-size:13px;margin-top:6px;">{{#imdb_rating}}{{#imdb_logo}}<img src="{{imdb_logo}}" width="32" height="16" alt="IMDb" style="display:inline-block;vertical-align:-3px;border:0;">{{/imdb_logo}}{{^imdb_logo}}<span style="background-color:#f5c518;background-image:linear-gradient(#f5c518,#f5c518);color:#000000;font-weight:700;border-radius:4px;padding:1px 5px;">IMDb</span>{{/imdb_logo}} <span class="gmail-screen"><span class="gmail-diff">{{imdb_rating}}</span></span>&nbsp;&nbsp;{{/imdb_rating}}{{#rt_critic}}{{#rt_critic_fresh}}🍅{{/rt_critic_fresh}}{{^rt_critic_fresh}}🤢{{/rt_critic_fresh}} <span class="gmail-screen"><span class="gmail-diff">{{rt_critic}}%</span></span>&nbsp;&nbsp;{{/rt_critic}}{{#rt_audience}}{{#rt_audience_fresh}}🍿{{/rt_audience_fresh}}{{^rt_audience_fresh}}🥤{{/rt_audience_fresh}} <span class="gmail-screen"><span class="gmail-diff">{{rt_audience}}%</span></span>{{/rt_audience}}</div>{{/has_ratings}}
    {{#overview}}<div style="font-size:13px;line-height:1.5;color:{{muted_color}};margin-top:8px;"><span class="gmail-screen"><span class="gmail-diff">{{overview}}</span></span></div>{{/overview}}
    {{#has_episodes}}<div style="margin-top:8px;">{{#episodes}}<div style="font-size:13px;padding:2px 0;">{{#url}}<a href="{{url}}" style="color:{{text_color}};text-decoration:none;">{{/url}}<span style="color:{{accent_color}};">{{episode_code}}</span> <span class="gmail-screen"><span class="gmail-diff">{{episode_name}}</span></span>{{#url}}</a>{{/url}}{{#runtime}} <span class="gmail-screen"><span class="gmail-diff"><span style="color:{{muted_color}};">· {{runtime}}</span></span></span>{{/runtime}}</div>{{/episodes}}</div>{{/has_episodes}}
  </td>
</tr>
</table>
</td></tr>
{{/items}}{{/is_list}}

{{#is_pairs}}
<tr><td style="padding:0;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="table-layout:fixed;">
{{#pair_rows}}
<tr>{{#cells}}{{#second}}<td width="10" style="width:10px;"></td>{{/second}}<td valign="top" style="background-image:linear-gradient({{card_color}},{{card_color}});border-radius:12px 12px 0 0;padding:8px 8px 0 8px;"><div class="pair-poster" style="height:{{pair_poster_height}}px;overflow:hidden;border-radius:8px;background-image:linear-gradient({{background_color}},{{background_color}});">{{#poster}}{{#url}}<a href="{{url}}">{{/url}}<img src="{{poster}}" width="{{pair_width}}" height="{{pair_poster_height}}" alt="" style="display:block;width:100%;height:100%;object-fit:cover;border:0;">{{#url}}</a>{{/url}}{{/poster}}</div></td>{{/cells}}{{#fill}}<td width="10" style="width:10px;"></td><td></td>{{/fill}}</tr>
<tr>{{#cells}}{{#second}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td>{{/second}}<td valign="top" style="background-image:linear-gradient({{card_color}},{{card_color}});padding:0 8px;">{{#pair_pick_line}}<div {{#pick_empty}}class="pick-empty" {{/pick_empty}}style="height:24px;line-height:24px;overflow:hidden;margin-top:8px;">{{#pick_label}}<span style="display:inline-block;vertical-align:middle;padding:2px 8px;border-radius:999px;background-color:{{accent_color}};background-image:linear-gradient({{accent_color}},{{accent_color}});color:{{accent_text_color}};font-size:12px;line-height:16px;font-weight:700;"><span class="gmail-screen"><span class="gmail-diff">{{pick_label}}</span></span></span>{{/pick_label}}</div>{{/pair_pick_line}}</td>{{/cells}}{{#fill}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td><td></td>{{/fill}}</tr>
<tr>{{#cells}}{{#second}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td>{{/second}}<td valign="top" style="background-image:linear-gradient({{card_color}},{{card_color}});padding:0 8px;"><div class="pair-title" style="height:{{pair_title_height}}px;overflow:hidden;overflow-wrap:anywhere;margin-top:8px;font-size:{{pair_title_px}}px;line-height:{{pair_title_line}}px;font-weight:700;"><span class="gmail-screen"><span class="gmail-diff">{{#url}}<a href="{{url}}" style="color:{{text_color}};text-decoration:none;">{{/url}}{{name}}{{#url}}</a>{{/url}}</span></span></div></td>{{/cells}}{{#fill}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td><td></td>{{/fill}}</tr>
<tr>{{#cells}}{{#second}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td>{{/second}}<td valign="top" style="background-image:linear-gradient({{card_color}},{{card_color}});padding:0 8px;">{{#pair_badge_line}}<div class="pair-small" style="height:18px;overflow:hidden;margin-top:4px;font-size:{{pair_small_px}}px;line-height:18px;color:{{accent_color}};font-weight:600;">{{badge}}{{#year}} <span style="color:{{muted_color}};font-weight:400;"><span class="gmail-screen"><span class="gmail-diff">{{#badge}}· {{/badge}}{{year}}</span></span></span>{{/year}}</div>{{/pair_badge_line}}</td>{{/cells}}{{#fill}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td><td></td>{{/fill}}</tr>
<tr>{{#cells}}{{#second}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td>{{/second}}<td valign="top" style="background-image:linear-gradient({{card_color}},{{card_color}});padding:0 8px 12px 8px;border-radius:0 0 12px 12px;">{{#pair_ratings_line}}<div class="pair-small" style="height:18px;overflow:hidden;margin-top:4px;font-size:{{pair_small_px}}px;line-height:18px;color:{{text_color}};">{{#has_ratings}}{{#imdb_rating}}{{#imdb_logo}}<img src="{{imdb_logo}}" width="28" height="14" alt="IMDb" style="display:inline-block;vertical-align:-3px;border:0;">{{/imdb_logo}}{{^imdb_logo}}<span style="background-color:#f5c518;background-image:linear-gradient(#f5c518,#f5c518);color:#000000;font-weight:700;border-radius:4px;padding:0 4px;">IMDb</span>{{/imdb_logo}} <span class="gmail-screen"><span class="gmail-diff">{{imdb_rating}}</span></span> {{/imdb_rating}}{{#rt_critic}}{{#rt_critic_fresh}}🍅{{/rt_critic_fresh}}{{^rt_critic_fresh}}🤢{{/rt_critic_fresh}} <span class="gmail-screen"><span class="gmail-diff">{{rt_critic}}%</span></span>{{/rt_critic}}{{/has_ratings}}</div>{{/pair_ratings_line}}</td>{{/cells}}{{#fill}}<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td><td></td>{{/fill}}</tr>
<tr><td colspan="3" style="height:10px;font-size:0;line-height:0;">&nbsp;</td></tr>
{{/pair_rows}}
</table>
</td></tr>
{{/is_pairs}}

{{#is_grid}}
<tr><td style="padding:0;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="{{gap}}" style="table-layout:fixed;border-collapse:separate;">
{{#grid_rows}}
<tr>
  {{#cells}}
  <td width="{{cell_percent}}" valign="top" style="background-image:linear-gradient({{card_color}},{{card_color}});border-radius:12px;padding:8px;">
    {{#url}}<a href="{{url}}" style="text-decoration:none;color:{{text_color}};">{{/url}}
    {{#poster}}<img src="{{poster}}" width="{{cell_width}}" alt="" style="display:block;width:100%;height:auto;border-radius:8px;border:0;">{{/poster}}
    {{^poster}}<div style="height:{{cell_height}}px;border-radius:8px;background-image:linear-gradient({{background_color}},{{background_color}});"></div>{{/poster}}
    {{#pick_label}}<div style="margin-top:8px;"><span style="display:inline-block;padding:1px 7px;border-radius:999px;background-color:{{accent_color}};background-image:linear-gradient({{accent_color}},{{accent_color}});color:{{accent_text_color}};font-size:10px;font-weight:700;"><span class="gmail-screen"><span class="gmail-diff">{{pick_label}}</span></span></span></div>{{/pick_label}}
    <div style="font-size:14px;font-weight:700;line-height:1.3;color:{{text_color}};margin-top:8px;"><span class="gmail-screen"><span class="gmail-diff">{{name}}{{#year}} <span style="color:{{muted_color}};font-weight:400;">({{year}})</span>{{/year}}</span></span></div>
    {{#url}}</a>{{/url}}
    {{#badge}}<div style="font-size:12px;color:{{accent_color}};font-weight:600;margin-top:3px;">{{badge}}</div>{{/badge}}
    {{#detail}}<div style="font-size:12px;color:{{muted_color}};margin-top:3px;"><span class="gmail-screen"><span class="gmail-diff">{{detail}}</span></span></div>{{/detail}}
    {{#has_ratings}}<div style="font-size:12px;margin-top:5px;">{{#imdb_rating}}{{#imdb_logo}}<img src="{{imdb_logo}}" width="28" height="14" alt="IMDb" style="display:inline-block;vertical-align:-3px;border:0;">{{/imdb_logo}}{{^imdb_logo}}<span style="background-color:#f5c518;background-image:linear-gradient(#f5c518,#f5c518);color:#000000;font-weight:700;border-radius:4px;padding:0 4px;">IMDb</span>{{/imdb_logo}} <span class="gmail-screen"><span class="gmail-diff">{{imdb_rating}}</span></span> {{/imdb_rating}}{{#rt_critic}}{{#rt_critic_fresh}}🍅{{/rt_critic_fresh}}{{^rt_critic_fresh}}🤢{{/rt_critic_fresh}} <span class="gmail-screen"><span class="gmail-diff">{{rt_critic}}%</span></span> {{/rt_critic}}{{#rt_audience}}{{#rt_audience_fresh}}🍿{{/rt_audience_fresh}}{{^rt_audience_fresh}}🥤{{/rt_audience_fresh}} <span class="gmail-screen"><span class="gmail-diff">{{rt_audience}}%</span></span>{{/rt_audience}}</div>{{/has_ratings}}
  </td>
  {{/cells}}
  {{#fill}}<td width="{{cell_percent}}"></td>{{/fill}}
</tr>
{{/grid_rows}}
</table>
</td></tr>
{{/is_grid}}

{{#is_cards}}{{#items}}
<tr><td style="padding:0 0 14px 0;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-image:linear-gradient({{card_color}},{{card_color}});border-radius:14px;overflow:hidden;">
  <tr><td {{#backdrop_bg}}background="{{backdrop_bg}}" {{/backdrop_bg}}style="padding:20px;background-image:linear-gradient({{card_color}},{{card_color}});{{#backdrop_bg}}background-image:url('{{backdrop_bg}}');background-size:cover;background-position:center;{{/backdrop_bg}}">
    {{#poster}}<img src="{{poster}}" alt="" width="112" style="display:block;width:112px;border-radius:8px;border:0;margin-bottom:14px;">{{/poster}}
    {{#pick_label}}<div style="margin-bottom:6px;"><span style="display:inline-block;padding:2px 9px;border-radius:999px;background-color:{{accent_color}};background-image:linear-gradient({{accent_color}},{{accent_color}});color:{{accent_text_color}};font-size:11px;font-weight:700;letter-spacing:0.3px;"><span class="gmail-screen"><span class="gmail-diff">{{pick_label}}</span></span></span></div>{{/pick_label}}
    <div style="font-size:20px;font-weight:700;line-height:1.3;"><span class="gmail-screen"><span class="gmail-diff">{{#url}}<a href="{{url}}" style="color:{{text_color}};text-decoration:none;">{{/url}}{{name}}{{#url}}</a>{{/url}}{{#year}} <span style="font-weight:400;color:{{muted_color}};">({{year}})</span>{{/year}}</span></span></div>
    {{#detail}}<div style="font-size:13px;color:{{muted_color}};margin-top:4px;"><span class="gmail-screen"><span class="gmail-diff">{{detail}}</span></span></div>{{/detail}}
    {{#has_ratings}}<div style="font-size:13px;margin-top:8px;">{{#imdb_rating}}{{#imdb_logo}}<img src="{{imdb_logo}}" width="32" height="16" alt="IMDb" style="display:inline-block;vertical-align:-3px;border:0;">{{/imdb_logo}}{{^imdb_logo}}<span style="background-color:#f5c518;background-image:linear-gradient(#f5c518,#f5c518);color:#000000;font-weight:700;border-radius:4px;padding:1px 5px;">IMDb</span>{{/imdb_logo}} <span class="gmail-screen"><span class="gmail-diff">{{imdb_rating}}</span></span>&nbsp;&nbsp;{{/imdb_rating}}{{#rt_critic}}{{#rt_critic_fresh}}🍅{{/rt_critic_fresh}}{{^rt_critic_fresh}}🤢{{/rt_critic_fresh}} <span class="gmail-screen"><span class="gmail-diff">{{rt_critic}}%</span></span>&nbsp;&nbsp;{{/rt_critic}}{{#rt_audience}}{{#rt_audience_fresh}}🍿{{/rt_audience_fresh}}{{^rt_audience_fresh}}🥤{{/rt_audience_fresh}} <span class="gmail-screen"><span class="gmail-diff">{{rt_audience}}%</span></span>{{/rt_audience}}</div>{{/has_ratings}}
    {{#badge}}<div style="display:inline-block;margin-top:10px;padding:4px 10px;border-radius:999px;background-color:{{accent_color}};background-image:linear-gradient({{accent_color}},{{accent_color}});color:{{accent_text_color}};font-size:12px;font-weight:700;"><span class="gmail-screen"><span class="gmail-diff">{{badge}}</span></span></div>{{/badge}}
    {{#tagline}}<div style="font-size:14px;font-style:italic;color:{{accent_color}};margin-top:10px;">{{tagline}}</div>{{/tagline}}
    {{#overview}}<div style="font-size:14px;line-height:1.55;margin-top:10px;"><span class="gmail-screen"><span class="gmail-diff">{{overview}}</span></span></div>{{/overview}}
    {{#cast}}<div style="font-size:12px;color:{{muted_color}};margin-top:10px;"><span class="gmail-screen"><span class="gmail-diff">{{t_starring}} {{cast}}</span></span></div>{{/cast}}
  </td></tr>
  {{#has_episodes}}<tr><td style="padding:0 20px 18px 20px;">
    {{#episodes}}
    <div style="border-top:1px solid {{divider_color}};padding-top:12px;margin-top:12px;">
      <div style="font-size:15px;font-weight:700;">{{#url}}<a href="{{url}}" style="color:{{text_color}};text-decoration:none;">{{/url}}<span style="color:{{accent_color}};">{{episode_code}}</span> <span class="gmail-screen"><span class="gmail-diff">· {{episode_name}}</span></span>{{#url}}</a>{{/url}}</div>
      <div style="font-size:12px;color:{{muted_color}};margin-top:3px;"><span class="gmail-screen"><span class="gmail-diff">{{#air_date}}{{t_aired}} {{air_date}}{{/air_date}}{{#runtime}} · {{runtime}}{{/runtime}}</span></span></div>
      {{#episode_synopsis}}<div style="font-size:14px;line-height:1.55;margin-top:6px;"><span class="gmail-screen"><span class="gmail-diff">{{episode_synopsis}}</span></span></div>{{/episode_synopsis}}
    </div>
    {{/episodes}}
  </td></tr>{{/has_episodes}}
</table>
</td></tr>
{{/items}}{{/is_cards}}

</table>
</td>{{/blocks}}
</tr></table>
</td></tr>
{{/layout_rows}}

{{#has_more}}
<tr><td style="padding:4px 4px 12px 4px;font-size:16px;color:{{muted_color}};"><span class="gmail-screen"><span class="gmail-diff">{{t_and_more}} {{more_count}} {{t_more}}</span></span></td></tr>
{{/has_more}}

{{#show_button}}
<tr><td align="center" style="padding:24px 0 8px 0;">
  <a href="{{server_url}}" style="display:inline-block;background-color:{{accent_color}};background-image:linear-gradient({{accent_color}},{{accent_color}});color:{{accent_text_color}};text-decoration:none;font-weight:700;font-size:17px;padding:13px 30px;border-radius:999px;"><span class="gmail-screen"><span class="gmail-diff">{{button_label}}</span></span></a>
</td></tr>
{{/show_button}}

<tr><td align="center" style="padding:20px 4px 0 4px;font-size:14px;line-height:1.6;color:{{muted_color}};"><span class="gmail-screen"><span class="gmail-diff">
  {{footer_text}}<br>
  {{#manage_url}}<a href="{{manage_url}}" style="color:{{muted_color}};">{{t_manage}}</a>{{/manage_url}}{{#manage_url}}{{#unsubscribe_url}} · {{/unsubscribe_url}}{{/manage_url}}{{#unsubscribe_url}}<a href="{{unsubscribe_url}}" style="color:{{muted_color}};">{{t_unsubscribe}}</a>{{/unsubscribe_url}}
</span></span></td></tr>

</table>
</td></tr>
</table>
</body>
</html>
`
