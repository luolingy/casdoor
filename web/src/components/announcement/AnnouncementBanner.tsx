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

import * as React from "react";
import i18next from "i18next";
import {Megaphone, X} from "lucide-react";
import * as AnnouncementBackend from "@/backend/AnnouncementBackend";
import {cn} from "@/lib/utils";

const DismissedKey = "dismissedAnnouncements";

/**
 * What a dismissal is remembered by. It carries the time the announcement was last changed, so that
 * editing a dismissed announcement shows it again instead of leaving it hidden forever.
 */
function announcementKey(announcement: any): string {
  return `${announcement.owner}/${announcement.name}@${announcement.updatedTime || announcement.createdTime || ""}`;
}

function readDismissed(): string[] {
  try {
    const value = JSON.parse(localStorage.getItem(DismissedKey) ?? "[]");
    return Array.isArray(value) ? value : [];
  } catch {
    return [];
  }
}

function writeDismissed(keys: string[]) {
  try {
    // the list only ever grows with the announcements of this site, but a deployment that keeps
    // creating them should not fill the storage of the browser either
    localStorage.setItem(DismissedKey, JSON.stringify(keys.slice(-200)));
  } catch {
    // a browser that refuses the storage simply shows every announcement again
  }
}

interface AnnouncementBannerProps {
  /** the organization of the visitor; the global announcements are always shown */
  organization?: string;
  className?: string;
  /** floating cards instead of the flush bars of the console */
  rounded?: boolean;
}

/**
 * The site-wide announcements: the enabled global ones and the enabled ones of the organization.
 * They are read through the public API, so the same component serves the console and the sign-in
 * pages, signed in or not.
 */
export function AnnouncementBanner({organization = "", className, rounded = false}: AnnouncementBannerProps) {
  const [announcements, setAnnouncements] = React.useState<any[]>([]);
  const [dismissed, setDismissed] = React.useState<string[]>(readDismissed);

  React.useEffect(() => {
    let cancelled = false;
    AnnouncementBackend.getActiveAnnouncements(organization)
      .then((res: any) => {
        if (!cancelled) {
          setAnnouncements(res.status === "ok" && Array.isArray(res.data) ? res.data : []);
        }
      })
      .catch(() => {
        if (!cancelled) {
          setAnnouncements([]);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [organization]);

  const visible = announcements.filter((announcement) => !dismissed.includes(announcementKey(announcement)));
  if (visible.length === 0) {
    return null;
  }

  const dismiss = (announcement: any) => {
    const keys = [...dismissed, announcementKey(announcement)];
    setDismissed(keys);
    writeDismissed(keys);
  };

  return (
    <div className={cn("flex flex-col", className)}>
      {visible.map((announcement) => (
        <div
          key={announcementKey(announcement)}
          role="status"
          className={cn(
            "flex items-start gap-3 border-primary/30 bg-primary/5 px-4 py-2 text-sm md:px-6",
            rounded ? "mb-2 rounded-lg border px-4" : "border-b",
          )}
        >
          <Megaphone className="mt-0.5 size-4 shrink-0 text-primary" />
          <div className="min-w-0 flex-1">
            {announcement.displayName ? <div className="font-medium">{announcement.displayName}</div> : null}
            {announcement.content ? (
              <div className="whitespace-pre-line break-words text-muted-foreground">{announcement.content}</div>
            ) : null}
          </div>
          <button
            type="button"
            aria-label={i18next.t("general:Close")}
            className="mt-0.5 shrink-0 rounded p-0.5 text-muted-foreground hover:bg-primary/10 hover:text-foreground"
            onClick={() => dismiss(announcement)}
          >
            <X className="size-4" />
          </button>
        </div>
      ))}
    </div>
  );
}
