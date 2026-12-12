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

package object

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/casdoor/casdoor/conf"
	"github.com/casdoor/casdoor/i18n"
	"github.com/casdoor/casdoor/util"
)

// MagicLink is a one-time sign-in link that was mailed to an email address. Only the
// hash of the token is stored, so the link in the mailbox is the only copy of the
// secret, and only the hash of the sign-in session's secret, which ties the link to
// the browser that asked for it.
type MagicLink struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Name        string `xorm:"varchar(100) notnull pk" json:"name"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`

	Application string `xorm:"varchar(100) notnull" json:"application"`
	Email       string `xorm:"varchar(100) index notnull" json:"email"`
	RemoteAddr  string `xorm:"varchar(100)" json:"remoteAddr"`
	SigninPath  string `xorm:"varchar(1000)" json:"-"`
	TokenHash   string `xorm:"varchar(100) index notnull" json:"-"`
	SessionHash string `xorm:"varchar(100) notnull" json:"-"`
	CodeHash    string `xorm:"varchar(100)" json:"-"`
	FailedTimes int    `xorm:"notnull default 0" json:"failedTimes"`
	Time        int64  `xorm:"notnull" json:"time"`
	IsUsed      bool   `xorm:"notnull" json:"isUsed"`
}

// MagicLinkCodeMaxFailedTimes is how many wrong codes a link takes before it is spent.
const MagicLinkCodeMaxFailedTimes = 5

// MagicLinkUrlPrefix is the short path mailed in a link, "/m/<token>". The sign-in page
// the link returns to is kept with the link instead of being spelled out in the mail.
const MagicLinkUrlPrefix = "/m/"

func generateMagicLinkToken() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func HashMagicLinkSecret(secret string) string {
	hash := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(hash[:])
}

// GetMagicLinkCode is the 6-digit code mailed with a link. It is derived from the link's
// token, so whoever opens the link in another browser can be shown the code to type
// into the browser that asked for it, which proves no more than the link itself does.
func GetMagicLinkCode(token string) string {
	hash := sha256.Sum256([]byte("magic-link-code:" + token))
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(hash[:4])%1000000)
}

func hashMagicLinkCode(name string, code string) string {
	return HashMagicLinkSecret(name + ":" + code)
}

func getMagicLinkTimeout() int64 {
	return conf.GetVerificationCodeTimeout()
}

func isLoopbackHost(host string) bool {
	hostname := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		hostname = h
	}

	hostname = strings.ToLower(strings.Trim(hostname, "[]"))
	return hostname == "localhost" || hostname == "127.0.0.1" || hostname == "::1" || strings.HasSuffix(hostname, ".localhost")
}

// getTrustedOriginFrontend is the site a link mailed to a user may point at. It is never
// taken from the request's "Host" header alone: a forged header would mail the one-time
// token or code in the link to the attacker's own site, so without a configured origin
// only a loopback host, which nobody else can receive, is trusted.
func getTrustedOriginFrontend(host string) (string, bool) {
	if conf.GetConfigString("origin") == "" && conf.GetConfigString("originFrontend") == "" && !isLoopbackHost(host) {
		return "", false
	}

	originFrontend, _ := GetOriginFromHost(host)
	return originFrontend, true
}

func getMagicLinkOrigin(host string, lang string) (string, error) {
	originFrontend, ok := getTrustedOriginFrontend(host)
	if !ok {
		return "", errors.New(i18n.Translate(lang, "verification:please set \"origin\" in conf/app.conf to send magic links"))
	}

	return originFrontend, nil
}

// isValidSigninPath keeps the link on Casdoor's own sign-in pages, the path is the one
// the browser that asked for the link was on.
func isValidSigninPath(signinPath string) bool {
	if signinPath == "" || len(signinPath) > 1000 || strings.ContainsAny(signinPath, "#\\") {
		return false
	}

	signinUrl, err := url.ParseRequestURI(signinPath)
	if err != nil || signinUrl.Scheme != "" || signinUrl.Host != "" {
		return false
	}

	path := signinUrl.Path
	return path == "/login" || strings.HasPrefix(path, "/login/") || strings.HasPrefix(path, "/cas/")
}

func getMagicLinkSigninPath(signinPath string, application *Application) string {
	if !isValidSigninPath(signinPath) {
		return fmt.Sprintf("/login/%s", url.PathEscape(application.Name))
	}

	return signinPath
}

func getMagicLinkUrl(origin string, token string) string {
	return fmt.Sprintf("%s%s%s", strings.TrimSuffix(origin, "/"), MagicLinkUrlPrefix, token)
}

// GetMagicLinkRedirectPath is where the short link "/m/<token>" sends the browser: the
// sign-in page the link was asked from, carrying the token. It only looks the link up,
// the token is claimed when that page posts it, so a mail scanner opening the link
// first does not use it up.
func GetMagicLinkRedirectPath(token string) (string, error) {
	signinPath := "/login"
	if token != "" && len(token) <= 100 {
		magicLink := &MagicLink{TokenHash: HashMagicLinkSecret(token)}
		existed, err := ormer.Engine.Get(magicLink)
		if err != nil {
			return "", err
		}

		if existed {
			signinPath = magicLink.SigninPath
			if !isValidSigninPath(signinPath) {
				signinPath = fmt.Sprintf("/login/%s", url.PathEscape(magicLink.Application))
			}
		}
	}

	signinUrl, err := url.ParseRequestURI(signinPath)
	if err != nil {
		return "", err
	}

	query := signinUrl.Query()
	query.Set("magicLinkToken", token)
	signinUrl.RawQuery = query.Encode()
	return signinUrl.String(), nil
}

func getMagicLinkEmailTitle(provider *Provider, organization *Organization) string {
	// the provider's own title is the one of its verification code mail, it is only
	// meant for the link when the provider's content is written for the link too
	if provider.Title != "" && strings.Contains(provider.Content, "%link") {
		return provider.Title
	}

	name := organization.DisplayName
	if name == "" {
		name = organization.Name
	}
	return fmt.Sprintf("Your sign-in link for %s", name)
}

func getMagicLinkEmailContent(provider *Provider, magicLinkUrl string, code string, user *User, lang string) string {
	content := provider.Content
	if !strings.Contains(content, "%link") {
		content = getDefaultMagicLinkEmailContent(lang)
	}

	content = strings.ReplaceAll(content, "<reset-link>", "")
	content = strings.ReplaceAll(content, "</reset-link>", "")
	content = strings.ReplaceAll(content, "%link", magicLinkUrl)
	content = strings.ReplaceAll(content, "%code", code)
	content = strings.ReplaceAll(content, "%expireTime", fmt.Sprintf("%d", getMagicLinkTimeout()))

	userString := "Hi"
	if user != nil {
		userString = user.GetFriendlyName()
	}
	return strings.Replace(content, "%{user.friendlyName}", userString, 1)
}

// getDefaultMagicLinkEmailContent is the mail an Email provider without a "%link" in
// its own content falls back to. It is the Aperture card the frontend's default
// emails are built in: a 600px table on the same canvas, a band of iris along the
// top edge, mono micro labels, and the same ink. Kept inline-styled and free of
// scripts, links and remote images, the way an inbox needs it.
func getDefaultMagicLinkEmailContent(lang string) string {
	if strings.HasPrefix(lang, "zh") {
		return defaultMagicLinkEmailContentZh
	}
	return defaultMagicLinkEmailContentEn
}

const defaultMagicLinkEmailContentEn = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="x-apple-disable-message-reformatting">
<meta name="color-scheme" content="light">
<title>Your sign-in link</title>
<style>
  body{margin:0;padding:0;width:100%!important;-webkit-text-size-adjust:100%;-ms-text-size-adjust:100%}
  table{border-collapse:collapse;mso-table-lspace:0;mso-table-rspace:0}
  a{text-decoration:none}
  @media (max-width:600px){
    .wrap{width:100%!important}
    .pad{padding-left:22px!important;padding-right:22px!important}
    .h1{font-size:24px!important;line-height:1.16!important}
    .code{font-size:27px!important;letter-spacing:5px!important}
  }
</style>
</head>
<body style="margin:0;padding:0;background:#f6f7f9;">
<div style="display:none;font-size:1px;color:#f6f7f9;line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;">
  One link and one code, good for %expireTime minutes, in the browser you asked from.
</div>

<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f6f7f9;">
<tr><td align="center" style="padding:30px 14px 42px;">

<table role="presentation" class="wrap" width="600" cellpadding="0" cellspacing="0" border="0"
       style="width:600px;max-width:600px;background:#ffffff;border:1px solid #e4e7ec;border-radius:12px;border-top:3px solid #5449e8;">

  <tr><td class="pad" style="padding:24px 34px 0;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr>
      <td valign="middle" style="font-family:'Segoe UI',Helvetica,Arial,sans-serif;font-size:11px;font-weight:bold;letter-spacing:2.4px;color:#101317;">
        CASDOOR AUTH
      </td>
      <td valign="middle" align="right" style="font-family:'Courier New',Courier,monospace;font-size:10px;letter-spacing:.6px;color:#656e7b;">
        sign-in link
      </td>
    </tr></table>
  </td></tr>

  <tr><td class="pad" style="padding:24px 34px 0;">
    <h1 class="h1" style="margin:0;font-family:'Segoe UI',Helvetica,Arial,sans-serif;font-size:27px;line-height:1.16;letter-spacing:-0.5px;font-weight:600;color:#101317;">
      Here is your link.
    </h1>
    <p style="margin:12px 0 0;font-family:'Segoe UI',Helvetica,Arial,sans-serif;font-size:14.5px;line-height:1.65;color:#565e6a;">
      %{user.friendlyName}, open it in the browser you asked from. It is good once, and it expires in %expireTime minutes.
    </p>
  </td></tr>

  <tr><td class="pad" style="padding:22px 34px 0;">
    <table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>
      <td bgcolor="#101317" style="border-radius:9px;">
        <a href="%link"
           style="display:inline-block;padding:13px 26px;font-family:'Segoe UI',Helvetica,Arial,sans-serif;font-size:14px;font-weight:600;color:#ffffff;">
          Sign in
        </a>
      </td>
    </tr></table>
    <p style="margin:10px 0 0;font-family:'Courier New',Courier,monospace;font-size:10.5px;letter-spacing:.5px;color:#6a7380;">
      single use · expires in %expireTime minutes
    </p>
  </td></tr>

  <tr><td class="pad" style="padding:20px 34px 0;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
           style="background:#fafbfc;border:1px solid #e9ecf1;border-radius:10px;">
      <tr><td align="center" style="padding:16px 16px 10px;">
        <p style="margin:0 0 7px;font-family:'Courier New',Courier,monospace;font-size:9.5px;letter-spacing:1.4px;color:#6a7380;">
          reading this on another device? type this code in the browser you asked from
        </p>
        <p class="code" style="margin:0;font-family:'Courier New',Courier,monospace;font-size:30px;font-weight:bold;letter-spacing:6px;color:#5449e8;">
          %code
        </p>
      </td></tr>
    </table>
  </td></tr>

  <tr><td class="pad" style="padding:20px 34px 0;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
           style="background:#fafbfc;border:1px solid #e9ecf1;border-radius:10px;">
      <tr><td style="padding:12px 14px;font-family:'Segoe UI',Helvetica,Arial,sans-serif;font-size:12px;line-height:1.7;color:#656e7b;">
        If the button was stripped, this is the same link:<br>
        <a href="%link" style="color:#5449e8;text-decoration:underline;word-break:break-all;">%link</a>
      </td></tr>
    </table>
  </td></tr>

  <tr><td class="pad" style="padding:20px 34px 26px;">
    <p style="margin:0;padding-top:16px;border-top:1px solid #e9ecf1;font-family:'Segoe UI',Helvetica,Arial,sans-serif;font-size:12.5px;line-height:1.7;color:#656e7b;">
      Not you? Ignore this email. The link and the code can only be used once, in the browser they were asked from, and they expire on their own.
    </p>
  </td></tr>

  <tr><td style="background:#fafbfc;border-top:1px solid #e9ecf1;padding:16px 34px 20px;border-radius:0 0 12px 12px;">
    <p style="margin:0;font-family:'Segoe UI',Helvetica,Arial,sans-serif;font-size:11.5px;line-height:1.7;color:#6a7380;">
      This is a security mail — a person reads replies. We never ask for a password by email.
    </p>
  </td></tr>

</table>
</td></tr>
</table>
</body>
</html>`

const defaultMagicLinkEmailContentZh = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="x-apple-disable-message-reformatting">
<meta name="color-scheme" content="light">
<title>您的登录链接</title>
<style>
  body{margin:0;padding:0;width:100%!important;-webkit-text-size-adjust:100%;-ms-text-size-adjust:100%}
  table{border-collapse:collapse;mso-table-lspace:0;mso-table-rspace:0}
  a{text-decoration:none}
  @media (max-width:600px){
    .wrap{width:100%!important}
    .pad{padding-left:22px!important;padding-right:22px!important}
    .h1{font-size:24px!important;line-height:1.16!important}
    .code{font-size:27px!important;letter-spacing:5px!important}
  }
</style>
</head>
<body style="margin:0;padding:0;background:#f6f7f9;">
<div style="display:none;font-size:1px;color:#f6f7f9;line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;">
  一个链接，一个验证码，%expireTime 分钟内有效，仅在您发起请求的浏览器中可用。
</div>

<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f6f7f9;">
<tr><td align="center" style="padding:30px 14px 42px;">

<table role="presentation" class="wrap" width="600" cellpadding="0" cellspacing="0" border="0"
       style="width:600px;max-width:600px;background:#ffffff;border:1px solid #e4e7ec;border-radius:12px;border-top:3px solid #5449e8;">

  <tr><td class="pad" style="padding:24px 34px 0;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr>
      <td valign="middle" style="font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:11px;font-weight:bold;letter-spacing:2.4px;color:#101317;">
        CASDOOR AUTH
      </td>
      <td valign="middle" align="right" style="font-family:'Courier New',Courier,monospace;font-size:10px;letter-spacing:.6px;color:#656e7b;">
        登录链接
      </td>
    </tr></table>
  </td></tr>

  <tr><td class="pad" style="padding:24px 34px 0;">
    <h1 class="h1" style="margin:0;font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:27px;line-height:1.3;font-weight:600;color:#101317;">
      这是您的登录链接。
    </h1>
    <p style="margin:12px 0 0;font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:14.5px;line-height:1.75;color:#565e6a;">
      %{user.friendlyName}，请在您发起请求的浏览器中打开它。只能使用一次，%expireTime 分钟后失效。
    </p>
  </td></tr>

  <tr><td class="pad" style="padding:22px 34px 0;">
    <table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>
      <td bgcolor="#101317" style="border-radius:9px;">
        <a href="%link"
           style="display:inline-block;padding:13px 26px;font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:14px;font-weight:600;color:#ffffff;">
          登录
        </a>
      </td>
    </tr></table>
    <p style="margin:10px 0 0;font-family:'Courier New',Courier,monospace;font-size:10.5px;letter-spacing:.5px;color:#6a7380;">
      仅可使用一次 · %expireTime 分钟后失效
    </p>
  </td></tr>

  <tr><td class="pad" style="padding:20px 34px 0;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
           style="background:#fafbfc;border:1px solid #e9ecf1;border-radius:10px;">
      <tr><td align="center" style="padding:16px 16px 10px;">
        <p style="margin:0 0 7px;font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:9.5px;letter-spacing:1.4px;color:#6a7380;">
          在另一台设备上阅读？请在发起请求的浏览器中输入此验证码
        </p>
        <p class="code" style="margin:0;font-family:'Courier New',Courier,monospace;font-size:30px;font-weight:bold;letter-spacing:6px;color:#5449e8;">
          %code
        </p>
      </td></tr>
    </table>
  </td></tr>

  <tr><td class="pad" style="padding:20px 34px 0;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
           style="background:#fafbfc;border:1px solid #e9ecf1;border-radius:10px;">
      <tr><td style="padding:12px 14px;font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:12px;line-height:1.7;color:#656e7b;">
        如果按钮被邮件客户端拦截，这就是同一个链接：<br>
        <a href="%link" style="color:#5449e8;text-decoration:underline;word-break:break-all;">%link</a>
      </td></tr>
    </table>
  </td></tr>

  <tr><td class="pad" style="padding:20px 34px 26px;">
    <p style="margin:0;padding-top:16px;border-top:1px solid #e9ecf1;font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:12.5px;line-height:1.75;color:#656e7b;">
      不是您本人操作？忽略此邮件即可。链接和验证码都只能使用一次，且仅在发起请求的浏览器中有效，它们会自行失效。
    </p>
  </td></tr>

  <tr><td style="background:#fafbfc;border-top:1px solid #e9ecf1;padding:16px 34px 20px;border-radius:0 0 12px 12px;">
    <p style="margin:0;font-family:'Microsoft YaHei','PingFang SC','Noto Sans SC',Helvetica,Arial,sans-serif;font-size:11.5px;line-height:1.75;color:#6a7380;">
      这是安全类邮件，回复会有人阅读。我们绝不会通过邮件索取密码。
    </p>
  </td></tr>

</table>
</td></tr>
</table>
</body>
</html>`

// isAllowSendMagicLink throttles the links the same way IsAllowSend() throttles the
// verification codes, an issued link leaves no verification record of its own.
func isAllowSendMagicLink(application *Application, email string, remoteAddr string, lang string) error {
	resendTimeoutInSeconds := int64(60)
	if application != nil && application.CodeResendTimeout > 0 {
		resendTimeoutInSeconds = int64(application.CodeResendTimeout)
	}

	now := time.Now().Unix()
	for _, magicLink := range []*MagicLink{{Email: email}, {RemoteAddr: remoteAddr}} {
		if magicLink.Email == "" && magicLink.RemoteAddr == "" {
			continue
		}

		has, err := ormer.Engine.Desc("time").Get(magicLink)
		if err != nil {
			return err
		}

		if has && now-magicLink.Time < resendTimeoutInSeconds {
			return fmt.Errorf(i18n.Translate(lang, "verification:you can only send one code in %ds"), resendTimeoutInSeconds)
		}
	}

	return nil
}

func addMagicLink(organization *Organization, application *Application, email string, remoteAddr string, signinPath string, token string, sessionHash string) error {
	name := util.GenerateId()
	magicLink := &MagicLink{
		Owner:       organization.Name,
		Name:        name,
		CreatedTime: util.GetCurrentTime(),
		Application: application.Name,
		Email:       email,
		RemoteAddr:  remoteAddr,
		SigninPath:  signinPath,
		TokenHash:   HashMagicLinkSecret(token),
		SessionHash: sessionHash,
		CodeHash:    hashMagicLinkCode(name, GetMagicLinkCode(token)),
		Time:        time.Now().Unix(),
		IsUsed:      false,
	}

	_, err := ormer.Engine.Insert(magicLink)
	return err
}

// SendMagicLinkToEmail mails a one-time sign-in link. The link is bound to the browser
// that asked for it through sessionHash, so a link that leaves the mailbox is of no use
// anywhere else.
func SendMagicLinkToEmail(organization *Organization, user *User, provider *Provider, remoteAddr string, dest string, host string, signinPath string, application *Application, sessionHash string, lang string) error {
	origin, err := getMagicLinkOrigin(host, lang)
	if err != nil {
		return err
	}

	if sessionHash == "" {
		return errors.New(i18n.Translate(lang, "verification:Please open the magic link in the browser you requested it from"))
	}

	err = IsAllowSend(user, remoteAddr, provider.Category, application, lang)
	if err != nil {
		return err
	}

	err = isAllowSendMagicLink(application, dest, remoteAddr, lang)
	if err != nil {
		return err
	}

	token, err := generateMagicLinkToken()
	if err != nil {
		return err
	}

	// the link is stored before it is mailed, so it can be opened the moment it arrives
	err = addMagicLink(organization, application, dest, remoteAddr, getMagicLinkSigninPath(signinPath, application), token, sessionHash)
	if err != nil {
		return err
	}

	title := getMagicLinkEmailTitle(provider, organization)
	content := getMagicLinkEmailContent(provider, getMagicLinkUrl(origin, token), GetMagicLinkCode(token), user, lang)
	err = SendEmail(provider, title, content, []string{dest}, organization.DisplayName)
	if err != nil {
		// a link that was never mailed must not hold back the next attempt
		_, deleteErr := ormer.Engine.Where("token_hash = ?", HashMagicLinkSecret(token)).Delete(&MagicLink{})
		if deleteErr != nil {
			return deleteErr
		}
		return err
	}

	return nil
}

// ConsumeMagicLink claims a link for a single sign-in. The claim is one conditional
// UPDATE, so two requests carrying the same token cannot both win it.
func ConsumeMagicLink(token string, sessionHash string, application *Application, lang string) (*MagicLink, error) {
	if token == "" {
		return nil, errors.New(i18n.Translate(lang, "verification:The magic link is invalid"))
	}

	magicLink := &MagicLink{TokenHash: HashMagicLinkSecret(token)}
	existed, err := ormer.Engine.Get(magicLink)
	if err != nil {
		return nil, err
	}
	if !existed || magicLink.Application != application.Name || magicLink.Owner != application.Organization {
		return nil, errors.New(i18n.Translate(lang, "verification:The magic link is invalid"))
	}
	if magicLink.IsUsed || magicLink.FailedTimes >= MagicLinkCodeMaxFailedTimes {
		return nil, errors.New(i18n.Translate(lang, "verification:The magic link has already been used"))
	}
	if time.Now().Unix()-magicLink.Time > getMagicLinkTimeout()*60 {
		return nil, errors.New(i18n.Translate(lang, "verification:The magic link has expired"))
	}
	if sessionHash == "" || sessionHash != magicLink.SessionHash {
		return nil, fmt.Errorf(i18n.Translate(lang, "verification:This link was requested from another browser. Go back to that browser and enter the code: %s"), GetMagicLinkCode(token))
	}

	return claimMagicLink(magicLink, lang)
}

func claimMagicLink(magicLink *MagicLink, lang string) (*MagicLink, error) {
	affected, err := ormer.Engine.Where("token_hash = ?", magicLink.TokenHash).And("is_used = ?", false).Cols("is_used").Update(&MagicLink{IsUsed: true})
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, errors.New(i18n.Translate(lang, "verification:The magic link has already been used"))
	}

	magicLink.IsUsed = true
	return magicLink, nil
}

// ConsumeMagicLinkCode claims the latest link mailed to the address with the code typed
// into the browser that asked for it, for a mail read on another device. Every wrong code
// counts against the link, which is spent after MagicLinkCodeMaxFailedTimes of them.
func ConsumeMagicLinkCode(email string, code string, sessionHash string, application *Application, lang string) (*MagicLink, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	code = strings.TrimSpace(code)
	if email == "" || code == "" || sessionHash == "" {
		return nil, errors.New(i18n.Translate(lang, "verification:Wrong verification code!"))
	}

	magicLink := &MagicLink{}
	existed, err := ormer.Engine.Where("owner = ? and application = ? and session_hash = ? and lower(email) = ?", application.Organization, application.Name, sessionHash, email).Desc("time").Get(magicLink)
	if err != nil {
		return nil, err
	}
	if !existed || magicLink.CodeHash == "" {
		return nil, errors.New(i18n.Translate(lang, "verification:Wrong verification code!"))
	}
	if magicLink.IsUsed || magicLink.FailedTimes >= MagicLinkCodeMaxFailedTimes {
		return nil, errors.New(i18n.Translate(lang, "verification:The magic link has already been used"))
	}
	if time.Now().Unix()-magicLink.Time > getMagicLinkTimeout()*60 {
		return nil, errors.New(i18n.Translate(lang, "verification:The magic link has expired"))
	}

	if hashMagicLinkCode(magicLink.Name, code) != magicLink.CodeHash {
		_, err = ormer.Engine.Where("token_hash = ?", magicLink.TokenHash).Incr("failed_times").Update(&MagicLink{})
		if err != nil {
			return nil, err
		}
		return nil, errors.New(i18n.Translate(lang, "verification:Wrong verification code!"))
	}

	return claimMagicLink(magicLink, lang)
}

// CheckMagicLinkSignup rejects a magic link signup for an application that asks the
// signup page for more than the link itself can answer.
func CheckMagicLinkSignup(application *Application, lang string) error {
	if !application.IsSelfSignupEnabled() || !application.IsSignupAllowedFor(application.Organization) {
		return errors.New(i18n.Translate(lang, "account:The application does not allow to sign up new account"))
	}

	for _, signupItem := range application.SignupItems {
		if signupItem == nil || !signupItem.Required {
			continue
		}

		switch signupItem.Name {
		case "ID", "Logo", "Username", "Display name", "Email", "Password", "Confirm password", "Agreement", "Invitation code", "Signup button", "Providers":
			continue
		default:
			return fmt.Errorf(i18n.Translate(lang, "verification:The signup item: %s is required, so the magic link cannot sign up a new user"), signupItem.Name)
		}
	}

	return nil
}
