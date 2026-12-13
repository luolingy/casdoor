import * as React from "react";
import i18next from "i18next";
import {Button} from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import {Label} from "@/components/ui/label";
import {Textarea} from "@/components/ui/textarea";
import * as UserBackend from "@/backend/UserBackend";
import * as Setting from "@/lib/setting";

// the backend refuses anything shorter, and the admin has to be able to judge the request
export const MIN_DEVELOPER_REASON_LENGTH = 10;
export const MAX_DEVELOPER_REASON_LENGTH = 1000;

/**
 * "Request to become a developer" on the account page. The role is granted per
 * organization, so the user says what they need it for and the admin of the
 * organization answers it from the developer request inbox.
 */
export function RequestDeveloperDialog({trigger, onRequested}: {trigger: React.ReactElement; onRequested?: () => void}) {
  const [open, setOpen] = React.useState(false);
  const [reason, setReason] = React.useState("");
  const [submitting, setSubmitting] = React.useState(false);

  const trimmed = reason.trim();
  const tooShort = trimmed.length < MIN_DEVELOPER_REASON_LENGTH;

  const submit = () => {
    if (tooShort || submitting) {
      return;
    }
    setSubmitting(true);
    UserBackend.requestDeveloper(trimmed)
      .then((res: any) => {
        if (res.status === "ok") {
          Setting.showMessage("success", i18next.t("user:Your request has been sent to the admin"));
          setOpen(false);
          setReason("");
          onRequested?.();
        } else {
          Setting.showMessage("error", res.msg);
        }
      })
      .finally(() => setSubmitting(false));
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(value) => {
        setOpen(value);
        if (!value) {
          setReason("");
        }
      }}
    >
      <DialogTrigger asChild>{trigger}</DialogTrigger>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{i18next.t("user:Request to become a developer")}</DialogTitle>
          <DialogDescription>{i18next.t("user:A developer can create applications in this organization")}</DialogDescription>
        </DialogHeader>
        <div className="space-y-2">
          <Label htmlFor="developer-request-reason">{i18next.t("user:Why do you need the developer role?")}</Label>
          <Textarea
            id="developer-request-reason"
            rows={5}
            maxLength={MAX_DEVELOPER_REASON_LENGTH}
            value={reason}
            onChange={(event) => setReason(event.target.value)}
            placeholder={i18next.t("user:For example, which applications you are going to build")}
          />
          <div className="text-right text-xs text-muted-foreground">
            {trimmed.length}/{MAX_DEVELOPER_REASON_LENGTH}
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => setOpen(false)}>
            {i18next.t("general:Cancel")}
          </Button>
          <Button disabled={tooShort || submitting} onClick={submit}>
            {i18next.t("general:Confirm")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
