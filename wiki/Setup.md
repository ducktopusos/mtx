# Setup

mtx uses one Matrix account. The account's homeserver is the source of truth;
the local database in `~/.local/share/mtx/` is a synced copy with encryption
keys.

## Before the first run

You need:

- Your full Matrix user ID, for example `@alice:example.org`.
- The account password, or an account that can log in through a browser.
- The account's recovery key if it already has encryption backup. Element
  shows it under **Settings → Encryption → Recovery key**.

## Log in

Start mtx:

```bash
mtx
```

It asks for:

1. **User ID** in the form `@name:server`. A value without the leading `@` is
   rejected.
2. **Homeserver URL**. mtx reads the server's client discovery document and
   offers the address it finds; press Enter to accept it, or type another URL.

Then it asks the homeserver which login methods it offers and uses the first
one that works:

### Browser login by device code

When the homeserver's authorization server supports the device-code grant, mtx
prints a URL and a code. Open the URL on any device, sign in, and approve the
request. If the page asks for a code, type the one mtx printed.

This is the preferred method for accounts on homeservers with next-generation
authentication. mtx registers itself as an OAuth client and stores the tokens.
It has no password for the account afterwards.

### Password login

If the homeserver offers password login, mtx asks for the password with echo
off.

### SSO login

If the homeserver offers only browser SSO, mtx starts a temporary callback
listener on `127.0.0.1`, prints a login URL, and waits. Finish the login in the
browser; the callback returns to mtx.

If the homeserver offers only browser OAuth without a device code, mtx reports
that the method is not supported and stops.

## Verify the device

Encrypted rooms need a device that the account trusts. After login, mtx checks
the account's cross-signing state:

- **Already verified:** nothing to do.
- **Secret storage exists:** mtx asks for the recovery key (or security
  passphrase). You have three attempts. Verification imports the cross-signing
  keys and the key-backup key, signs this device, and starts syncing.
- **No secret storage:** mtx offers to set up cross-signing and key backup. It
  prints a new recovery key. Save it in a password manager before continuing;
  you need it to verify future devices and to restore history.

On a password session, setting up encryption asks for the account password
again. On an OAuth session, the homeserver may require you to approve the
change on its account page first. mtx prints that page's URL and waits.

Declining the setup stops mtx, because an unverified device cannot read
encrypted rooms.

## Import keys from Element

If old messages stay undecryptable after verification, import a key export:

```bash
mtx --import-keys element-keys.txt
```

mtx must already be logged in. It asks for the export's passphrase, imports the
Megolm sessions, and prints how many it imported out of the total.

## Log out

```bash
mtx --logout
```

This ends the session on the homeserver, then removes the database, its WAL
files, `pickle.key`, and the decrypted image cache. The configuration file and
custom themes are untouched.

If the server cannot be reached, mtx keeps the local data so the session can be
ended another way. It prints the account-management URL when the homeserver
provides one, or tells you to remove the session in another client. Run
`mtx --logout` again after that, or delete `~/.local/share/mtx/` yourself.

## Troubleshooting

| Symptom | What to check |
|---|---|
| `user ID must look like @name:server` | Include the full ID, with the leading `@` and the server after `:`. |
| Discovery finds the wrong homeserver | Type the homeserver's base URL when mtx asks. |
| Login method not supported | The homeserver offers only OAuth without a device code. Use a client that can complete that flow, or ask the server administrator. |
| Encrypted rooms stay empty | Verify the device, or import a key export. Late keys arrive through sync and re-render rows in place. |
| Verification fails three times | Check the recovery key in Element. A passphrase is accepted where the server stores one. |

## Files created

```
~/.local/share/mtx/matrix.db        rooms, events, account and encryption state
~/.local/share/mtx/pickle.key       key that encrypts the Olm/Megolm secrets
~/.local/share/mtx/recent-emoji.json
~/.cache/mtx/matrix.log             engine log
~/.cache/mtx/images/                decrypted image cache
```

`mtx --logout` removes the account files and the image cache. The log remains
until you delete it.
