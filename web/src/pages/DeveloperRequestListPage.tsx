import * as React from "react";
import i18next from "i18next";
import {CrudListPage} from "@/components/crud/CrudListPage";
import {UnauthorizedPage} from "@/components/common/UnauthorizedPage";
import {linkColumn, organizationColumn, textColumn} from "@/components/crud/columns";
import type {ColumnDef} from "@/components/crud/types";
import {useAccount} from "@/hooks/use-account";
import {useOrganizationFilter} from "@/hooks/use-organization";
import * as UserBackend from "@/backend/UserBackend";
import * as Setting from "@/lib/setting";

/**
 * The users who asked for the developer role and are waiting for an answer. A
 * global admin sees every organization at once, an organization admin only their
 * own; both answer with the same approve/reject pair.
 */
export default function DeveloperRequestListPage() {
  const {account} = useAccount();
  // "" means the console is not scoped to one organization, so the global list is asked
  const organizationName = useOrganizationFilter();
  const isGlobal = organizationName === "";

  const review = (record: any, approve: boolean, refresh: () => void) => {
    UserBackend.reviewDeveloperRequest(record.owner, record.name, approve)
      .then((res: any) => {
        if (res.status === "ok") {
          Setting.showMessage("success", i18next.t("general:Successfully saved"));
          refresh();
        } else {
          Setting.showMessage("error", res.msg);
        }
      })
      .catch((error) => Setting.showMessage("error", `${i18next.t("general:Failed to connect to server")}: ${error}`));
  };

  const columns: ColumnDef<any>[] = [
    organizationColumn(150, "owner", undefined, "left"),
    linkColumn<any>({dataIndex: "name", to: (record) => `/users/${record.owner}/${record.name}`, width: 170}),
    textColumn({dataIndex: "displayName", title: i18next.t("general:Display name"), width: 150}),
    {
      // the reason is what the request is judged on, so it gets the room
      dataIndex: "developerRequestReason",
      title: i18next.t("user:Reason"),
      width: 380,
      render: (value) => <span className="whitespace-pre-wrap break-words text-sm">{value}</span>,
    },
    textColumn({dataIndex: "email", title: i18next.t("general:Email"), width: 200, searchable: true}),
    textColumn({dataIndex: "developerRequestedAt", title: i18next.t("user:Requested at"), width: 170}),
  ];

  if (!Setting.isAdminUser(account)) {
    return <UnauthorizedPage />;
  }

  return (
    <CrudListPage<any>
      title={i18next.t("user:Developer requests")}
      description={i18next.t("user:Approve or reject the users who want to create applications in their organization")}
      columns={columns}
      deps={[organizationName, isGlobal]}
      fetch={(q) =>
        isGlobal
          ? UserBackend.getGlobalUsers(q.page, q.pageSize, "developerRequest", "Pending", q.sortField, q.sortOrder)
          : UserBackend.getUsers(
            organizationName,
            q.page,
            q.pageSize,
            "developerRequest",
            "Pending",
            q.sortField,
            q.sortOrder,
          )
      }
      rowKey={(row) => `${row.owner}/${row.name}`}
      editUrl={(record) => `/users/${record.owner}/${record.name}`}
      rowActions={(record, _index, {refresh}) => [
        {
          key: "approve",
          label: i18next.t("user:Approve"),
          confirm: {title: i18next.t("user:Sure to approve this request"), description: record.developerRequestReason},
          onSelect: () => review(record, true, refresh),
        },
        {
          key: "reject",
          label: i18next.t("user:Reject request"),
          destructive: true,
          confirm: {title: i18next.t("user:Sure to reject this request"), description: record.developerRequestReason},
          onSelect: () => review(record, false, refresh),
        },
      ]}
    />
  );
}
