import i18next from "i18next";
import {useParams} from "react-router-dom";
import {SimpleEditPage, type EditField} from "@/components/crud/SimpleEditPage";
import {useAccount} from "@/hooks/use-account";
import {useOrganizationOptions} from "@/hooks/use-options";
import * as AnnouncementBackend from "@/backend/AnnouncementBackend";
import * as Setting from "@/lib/setting";

export default function AnnouncementEditPage() {
  const {organizationName = "", announcementName = ""} = useParams();
  const {account} = useAccount();
  const organizations = useOrganizationOptions();

  const fields: EditField[] = [
    {
      // "admin" is the owner of a global announcement, the one every organization shows
      type: "select",
      name: "owner",
      labelKey: "general:Scope",
      options: () => [{label: i18next.t("general:Global"), value: "admin"}, ...organizations],
      disabled: () => !Setting.isAdminUser(account),
    },
    {type: "text", name: "name", labelKey: "general:Name", required: true},
    {type: "text", name: "displayName", labelKey: "general:Title"},
    {type: "textarea", name: "content", labelKey: "general:Content", rows: 6},
    {type: "switch", name: "enabled", labelKey: "general:Enabled"},
  ];

  return (
    <SimpleEditPage
      titleKey="general:Edit Announcement"
      backTo="/announcements"
      deps={[organizationName, announcementName]}
      fields={fields}
      fetch={() => AnnouncementBackend.getAnnouncement(organizationName, announcementName)}
      add={(record) => AnnouncementBackend.addAnnouncement(record)}
      update={(record) => AnnouncementBackend.updateAnnouncement(organizationName, announcementName, record)}
      editUrl={(record) => `/announcements/${record.owner}/${record.name}`}
    />
  );
}
