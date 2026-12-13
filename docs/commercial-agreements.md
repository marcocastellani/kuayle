# Try project commercial agreements locally

Follow the [development quick start](development.md#local-dev) on a disposable
local database and apply migrations. Use fictional customers and files.

1. Sign in as the workspace owner. In **Settings → Members**, open your
   management permissions and grant yourself the workspace **Direction**
   profile. Create two projects you can see.
2. In **Settings → Clients**, create a customer. Use **Divisions and contacts**
   to add a division and two contacts. Use **Edit** to set the customer code,
   VAT number or notes.
3. In **Settings → Commercial agreements**, create one accepted offer with
   code `OF-DEMO`.
4. Select the first project and link the offer as **Fixed price**, for
   €10,000 and 6,000 budget minutes. Select the second and link the same offer
   as **Hourly**, for €100/h and an optional cap. Choose contacts independently
   in each project. Link all the projects before uploading shared files. Under
   **Offer documents**, upload an offer and a purchase order of up to 10 MB each.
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
