# Roles and permissions

[User guide](./Home.md) · [简体中文](./zh/角色与权限.md)

Use a regular account for ongoing access to specific processes. To show someone a single live terminal for a limited time, create a share link.

## Choose a role

| Role | Access |
| --- | --- |
| `root` | Full administration, including system settings, accounts, permissions and process definitions. |
| `admin` | Operate processes, including remote nodes. Manage tasks, webhooks and terminal shares. View events and metrics. |
| `user` | Use the local processes and log history assigned to the account. |
| `guest` | A role defined internally. The user creation form offers Admin and Regular User. A share link works without creating an account. |

Give each team member a separate account. Reserve `root` for administration. Change your own password through **Settings → Change Password**.

## Grant access to one process

1. As `root`, open **Users → Add User** and choose **Regular User**.
2. Open **Edit Permissions** for the new account. Find the target process, for example `demo-worker`. Each switch saves separately.
3. Turn on **Owner** to list the process, then grant only the additional permissions needed.

| Goal | Switches to enable |
| --- | --- |
| See the process in the list | Owner |
| Search saved output | Owner, Log |
| Watch live output without typing | Owner, Terminal |
| Type into a terminal | Owner, Terminal, Write |
| Start or stop a service | Owner and the required Start or Stop switch |

**Owner** controls listing. When removing access, turn off the individual action switches as well. Verify the result in a new session using the regular account. If logs are empty, also check [Log Report](./Log-Storage-and-Search.md).

## Share a terminal temporarily

As `root` or `admin`, open **Create Share Link** for a running local process. Set a short validity period in minutes. Leave **Allow Write Access** off for a read-only session.

- Anyone with the link can use its permissions. Keep it out of shared logs and public channels.
- Delete the link in **Share Links** or with `./gpm wsshare delete ID` to block new connections. Existing sessions can remain open until they disconnect or expire.
- To interrupt current terminal sessions, **Get Control** disconnects everyone and temporarily reserves input for the controller. Warn connected users first.
- Check [`ProcessConnect` events](./Events-and-Retention.md) to see who connected and when. These events omit terminal input.
