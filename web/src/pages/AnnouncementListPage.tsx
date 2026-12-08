import * as React from "react";
import i18next from "i18next";
import {Link} from "react-router-dom";
import {CrudListPage} from "@/components/crud/CrudListPage";
import {boolColumn, dateColumn, linkColumn, textColumn} from "@/components/crud/columns";
import type {ColumnDef} from "@/components/crud/types";
import {useAccount} from "@/hooks/use-account";
import {useOrganizationFilter} from "@/hooks/use-organization";
import * as AnnouncementBackend from "@/backend/AnnouncementBackend";
import {newAnnouncement} from "@/pages/defaults";
import * as Setting from "@/lib/setting";

export default function AnnouncementListPage() {
  const {account} = useAccount();
  // "All" for a global admin means every owner, which is where the global announcements live
  const organizationName = useOrganizationFilter();

  const columns: ColumnDef<any>[] = [
    {
      dataIndex: "owner",
      title: i18next.t("general:Scope"),
      width: 160,
      sortable: true,
      searchable: true,
      render: (value: string) =>
        value === "admin" ? (
          <span className="font-medium">{i18next.t("general:Global")}</span>
        ) : (
          <Link to={`/organizations/${value}`} className="underline-offset-4 hover:underline">
            {value}
          </Link>
        ),
    },
    linkColumn({dataIndex: "name", to: (r) => `/announcements/${r.owner}/${r.name}`, width: 160}),
    textColumn({dataIndex: "displayName", title: i18next.t("general:Title"), width: 220, searchable: true}),
    {
      dataIndex: "content",
      title: i18next.t("general:Content"),
      width: 360,
      sortable: true,
      searchable: true,
      // an announcement is a paragraph, so the cell shows its opening words only
      render: (value: string) => (value ? Setting.getShortText(value, 60) : null),
    },
    boolColumn({dataIndex: "enabled", title: i18next.t("general:Enabled")}),
    dateColumn(),
  ];

  return (
    <CrudListPage
      title={i18next.t("general:Announcements")}
      description={i18next.t("general:A global announcement is shown to everyone, an organization's own only to its users")}
      columns={columns}
      formType="announcements"
      deps={[organizationName]}
      fetch={(q) =>
        AnnouncementBackend.getAnnouncements(organizationName, q.page, q.pageSize, q.searchedColumn, q.searchText, q.sortField, q.sortOrder)
      }
      newRecord={account ? () => newAnnouncement(account) : undefined}
      editUrl={(r) => `/announcements/${r.owner}/${r.name}`}
      remove={(r) => AnnouncementBackend.deleteAnnouncement(r)}
    />
  );
}
