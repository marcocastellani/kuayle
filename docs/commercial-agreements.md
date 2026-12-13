# Try project commercial agreements locally

Follow the [development quick start](development.md#local-dev) on a disposable
local database and apply migrations. Use fictional customers and files.

1. Sign in as the workspace owner. In **Settings → Members**, open your
   management permissions and grant yourself the workspace **Direction**
   profile. Create two projects you can see.
2. In **Settings → Clients**, create a customer and open **Divisions and
   contacts** on its row. Choose **Add division** or **Add contact** to open
   that form. Divisions are customer departments or units. A contact is a person
   and appears under their division, or under **Contacts without a division**.
   A contact needs a first and last name. Use **Optional details** for role,
   email or phone. The row's
   actions menu opens the customer editor for the code, VAT number or notes.
3. In **Settings → Commercial agreements**, select the first project. Choose
   **New accepted offer**, enter the customer, the acceptance date and code
   `OF-DEMO`, then set the fixed price to €10,000. Open **Optional details** to
   enter 6,000 budget minutes, the purchase order and any contacts. Save with
   **Link agreement**.
4. Select the second project and reuse `OF-DEMO` as **Hourly**, for €100/h and
   an optional cap. Choose contacts independently in each project. Link all of
   the projects before uploading shared files. The saved agreement shows
   **Offer documents**, where you can upload files of up to 10 MB each. Use the
   **Accepted offers** panel when you need to manage offers independently.
5. On the fixed project, record an approved change for €2,000 and 900 minutes.
   The original €10,000 and 6,000 minutes stay visible alongside €12,000 and
   6,900 minutes and the change reference. On the hourly project, record a
   rate with its effective date and inspect the history.
6. For the privacy check, link one project from a private team and test the
   document URL from a second account with commercial rights but without access
   to that team. The project and the shared document are unavailable to that
   account, even though its commercial profile can read workspace offers.

An Account assigned to a single project can register its accepted offer from
the project agreement form. The offer picker only includes offers this Account
can already read through an assigned project. Workspace commercial profiles
can select from the shared offer catalog.

The two settings pages use the same permission checks as their APIs. Project
terms use integer cents and minutes. A project can have one initial agreement.
A shared document is served as a download only after checking access to every
linked project. Restrictions from a removed team project still apply. Workspace transfer exports omit the commercial registry;
instance database backups include it.
