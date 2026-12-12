// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

/**
 * The default transactional emails, in the Aperture direction of the sign-in
 * surface: one 600px card on the same canvas, a three-pixel band of colour along
 * its top edge, a monospace micro label over every block, and the same ink.
 *
 * These are the strings an Email provider starts from, so they are written the
 * way an email has to be: a table layout, inline styles, one media query, and
 * nothing the inbox would have to fetch — no <script>, no <link>, no web font,
 * no remote image. The placeholders the backend substitutes are left intact:
 *
 *   %s                   the verification code
 *   %code                the invitation code
 *   %link                the link, inside <reset-link> … </reset-link>
 *   %{user.friendlyName} the recipient's name
 */

const CANVAS = "#f6f7f9";
const CARD = "#ffffff";
const INK = "#101317";
const BODY = "#565e6a";
/* the template's #848d9a sits at 3.4:1 on the card and its #9aa2ad at 2.5:1,
   both under WCAG AA for the small print they carry; these two steps keep the
   quiet tone and clear it */
const DIM = "#656e7b";
const FAINT = "#6a7380";
const HAIR = "#e4e7ec";
const HAIR_SOFT = "#e9ecf1";
const ROW_LINE = "#f0f2f6";
const WASH = "#fafbfc";
const IRIS = "#5449e8";

const SANS = "'Segoe UI',Helvetica,Arial,sans-serif";
const MONO = "'Courier New',Courier,monospace";

interface EmailBlock {
  /** the mono micro label over the block, or "" for none */
  label?: string;
  /** the rows of a definition block */
  rows?: [string, string][];
  /** a paragraph */
  body?: string;
  /** a line of small print under the block */
  note?: string;
}

interface EmailShellOptions {
  /** the browser tab and the phone inbox list both read this */
  title: string;
  /** the hidden first line a preview shows next to the subject */
  preheader: string;
  /** the mono label in the header's right corner */
  stamp: string;
  heading: string;
  lede: string;
  /** the primary button, drawn as a table cell so Outlook keeps its corners */
  button?: {label: string; href: string};
  /** the code, in the mono face, under the button */
  code?: string;
  /** the block under the button: where the code is typed, what was requested */
  blocks?: EmailBlock[];
  /** the closing paragraph above the rule */
  closing: string;
  /** the line in the footer, above the address */
  footerNote: string;
  /** "en" or "zh": a Chinese mail takes the system CJK stack and its own lang */
  lang?: "en" | "zh";
}

const SANS_ZH = "'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif";

function escapeAttr(value: string): string {
  return value.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
}

/**
 * The frame every one of these emails is built in: preheader, card, brand row,
 * heading, lede, the optional button and code, the optional blocks, the closing
 * paragraph and the footer. Everything inside it is already inline-styled.
 *
 * A Chinese mail swaps the sans stack for the system CJK one and keeps the mono
 * bits in Courier New, which has no CJK glyphs and so falls back per character —
 * exactly what a code or an address wants.
 */
function renderEmail(options: EmailShellOptions): string {
  const {
    title, preheader, stamp, heading, lede, button, code, blocks = [], closing, footerNote, lang = "en",
  } = options;

  const sans = lang === "zh" ? SANS_ZH : SANS;

  const brandRow = `
  <tr><td class="pad" style="padding:24px 34px 0;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr>
      <td valign="middle" style="font-family:${sans};font-size:11px;font-weight:bold;letter-spacing:2.4px;color:${INK};">
        CASDOOR AUTH
      </td>
      <td valign="middle" align="right" style="font-family:${MONO};font-size:10px;letter-spacing:.6px;color:${DIM};">
        ${stamp}
      </td>
    </tr></table>
  </td></tr>`;

  const headRow = `
  <tr><td class="pad" style="padding:24px 34px 0;">
    <h1 class="h1" style="margin:0;font-family:${sans};font-size:27px;line-height:1.16;letter-spacing:${lang === "zh" ? "0" : "-0.5px"};font-weight:600;color:${INK};">
      ${heading}
    </h1>
    <p style="margin:12px 0 0;font-family:${sans};font-size:14.5px;line-height:${lang === "zh" ? "1.75" : "1.65"};color:${BODY};">
      ${lede}
    </p>
  </td></tr>`;

  const actionRow = button || code
    ? `
  <tr><td class="pad" style="padding:22px 34px 0;">
${button ? `    <table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>
      <td bgcolor="${INK}" style="border-radius:9px;">
        <a href="${escapeAttr(button.href)}"
           style="display:inline-block;padding:13px 26px;font-family:${sans};font-size:14px;font-weight:600;color:#ffffff;">
          ${button.label}
        </a>
      </td>
    </tr></table>` : ""}
${code ? `    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
           style="margin-top:${button ? "18" : "0"}px;background:${WASH};border:1px solid ${HAIR_SOFT};border-radius:10px;">
      <tr><td align="center" style="padding:16px 16px 10px;">
        <p style="margin:0 0 7px;font-family:${MONO};font-size:9.5px;letter-spacing:1.4px;color:${FAINT};">
          ${lang === "zh" ? "或输入此验证码" : "or type this code"}
        </p>
        <p class="code" style="margin:0;font-family:${MONO};font-size:30px;font-weight:bold;letter-spacing:6px;color:${IRIS};">
          ${code}
        </p>
      </td></tr>
    </table>` : ""}
  </td></tr>`
    : "";

  const blockRows = blocks.map((block) => {
    const label = block.label
      ? `    <p style="margin:0 0 6px;font-family:${MONO};font-size:9.5px;letter-spacing:.9px;color:${FAINT};">${block.label}</p>\n`
      : "";
    const rows = block.rows?.length
      ? `    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
           style="border-top:1px solid ${HAIR_SOFT};">
${block.rows.map(([key, value], index) => {
    const last = index === block.rows!.length - 1;
    const line = last ? "" : `border-bottom:1px solid ${ROW_LINE};`;
    return `      <tr>
        <td class="k" width="34%" style="padding:8px 0;${line}font-family:${MONO};font-size:10.5px;color:${DIM};">${key}</td>
        <td style="padding:8px 0;${line}font-family:${MONO};font-size:11.5px;color:${INK};">${value}</td>
      </tr>`;
  }).join("\n")}
    </table>`
      : "";
    const body = block.body
      ? `    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
           style="background:${WASH};border:1px solid ${HAIR_SOFT};border-radius:10px;">
      <tr><td style="padding:12px 14px;font-family:${sans};font-size:12px;line-height:1.7;color:${DIM};">
        ${block.body}
      </td></tr>
    </table>`
      : "";
    const note = block.note
      ? `    <p style="margin:10px 0 0;font-family:${MONO};font-size:10.5px;letter-spacing:.5px;color:${FAINT};">${block.note}</p>`
      : "";
    return `
  <tr><td class="pad" style="padding:20px 34px 0;">
${label}${rows}${body}${note}
  </td></tr>`;
  }).join("");

  return `<!doctype html>
<html lang="${lang === "zh" ? "zh-CN" : "en"}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="x-apple-disable-message-reformatting">
<meta name="color-scheme" content="light">
<title>${title}</title>
<style>
  body{margin:0;padding:0;width:100%!important;-webkit-text-size-adjust:100%;-ms-text-size-adjust:100%}
  table{border-collapse:collapse;mso-table-lspace:0;mso-table-rspace:0}
  a{text-decoration:none}
  @media (max-width:600px){
    .wrap{width:100%!important}
    .pad{padding-left:22px!important;padding-right:22px!important}
    .h1{font-size:24px!important;line-height:1.16!important}
    .code{font-size:27px!important;letter-spacing:5px!important}
    .k{display:block!important;width:100%!important;padding:0 0 1px!important}
  }
</style>
</head>
<body style="margin:0;padding:0;background:${CANVAS};">
<div style="display:none;font-size:1px;color:${CANVAS};line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;">
  ${preheader}
</div>

<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:${CANVAS};">
<tr><td align="center" style="padding:30px 14px 42px;">

<table role="presentation" class="wrap" width="600" cellpadding="0" cellspacing="0" border="0"
       style="width:600px;max-width:600px;background:${CARD};border:1px solid ${HAIR};border-radius:12px;border-top:3px solid ${IRIS};">
${brandRow}
${headRow}
${actionRow}
${blockRows}

  <tr><td class="pad" style="padding:20px 34px 26px;">
    <p style="margin:0;padding-top:16px;border-top:1px solid ${HAIR_SOFT};font-family:${sans};font-size:12.5px;line-height:1.7;color:${DIM};">
      ${closing}
    </p>
  </td></tr>

  <tr><td style="background:${WASH};border-top:1px solid ${HAIR_SOFT};padding:16px 34px 20px;border-radius:0 0 12px 12px;">
    <p style="margin:0;font-family:${sans};font-size:11.5px;line-height:1.7;color:${FAINT};">
      ${footerNote}
    </p>
  </td></tr>

</table>
</td></tr>
</table>
</body>
</html>`;
}

/**
 * The mail an Email provider sends for a verification code: a code to type, the
 * reset link when the page it was asked from is trusted, and what to do when it
 * was not you.
 *
 * The link lives inside `<reset-link> … </reset-link>` on purpose: the backend
 * drops the whole block for a plain sign-in code and only fills `%link` for a
 * password reset asked from a trusted page (object/verification.go).
 */
export function getVerificationEmailContent(lang: "en" | "zh" = "en"): string {
  if (lang === "zh") {
    return renderEmail({
      lang: "zh",
      title: "您的验证码",
      preheader: "一个验证码，十分钟内有效，只能使用一次。",
      stamp: "验证码",
      heading: "这是您的验证码。",
      lede: "%{user.friendlyName}，用此验证码完成登录。十分钟内有效，且只能使用一次。",
      code: "%s",
      blocks: [
        {
          label: "或打开此链接",
          body: `<reset-link>重置密码：<a href="%link" style="color:${IRIS};text-decoration:underline;">%link</a></reset-link>`,
        },
      ],
      closing: "不是您本人操作？忽略此邮件即可，验证码会自行失效。没有您的密码，任何人都无法用它登录。",
      footerNote: "这是安全类邮件，回复会有人阅读。我们绝不会通过邮件索取密码。",
    });
  }

  return renderEmail({
    title: "Your verification code",
    preheader: "One code, ten minutes, and it is only good once.",
    stamp: "verification",
    heading: "Here is your code.",
    lede: "%{user.friendlyName}, use this code to finish signing in. It is good for ten minutes and can be used once.",
    code: "%s",
    blocks: [
      {
        label: "or open this link",
        body: `<reset-link>Reset your password: <a href="%link" style="color:${IRIS};text-decoration:underline;">%link</a></reset-link>`,
      },
    ],
    closing: "Not you? Ignore this email and the code expires on its own. Nobody can sign in with it without your password.",
    footerNote: "This is a security mail — a person reads replies. We never ask for a password by email.",
  });
}

/**
 * The mail an Email provider sends for an invitation: the code that opens the
 * signup form, and the link that fills it in.
 */
export function getInvitationEmailContent(lang: "en" | "zh" = "en"): string {
  if (lang === "zh") {
    return renderEmail({
      lang: "zh",
      title: "您收到一份邀请",
      preheader: "一个验证码，一个链接，账号就是您的。",
      stamp: "邀请",
      heading: "您收到一份邀请。",
      lede: "%{user.friendlyName}，有人为您预留了位置。点击下方链接，或在注册页输入验证码。",
      button: {label: "接受邀请", href: "%link"},
      code: "%code",
      closing: "如果这不是您期待的邮件，请忽略。邀请会自行失效，也不会创建任何账号。",
      footerNote: "这是邀请类邮件，回复会有人阅读。",
    });
  }

  return renderEmail({
    title: "You have been invited",
    preheader: "One code and one link, and the account is yours.",
    stamp: "invitation",
    heading: "You have been invited.",
    lede: "%{user.friendlyName}, someone opened a place for you here. Use the link below, or type the code on the signup page.",
    button: {label: "Accept the invitation", href: "%link"},
    code: "%code",
    closing: "If you were not expecting this, ignore the email. The invitation expires on its own and no account is created.",
    footerNote: "This is an invitation mail — a person reads replies.",
  });
}
