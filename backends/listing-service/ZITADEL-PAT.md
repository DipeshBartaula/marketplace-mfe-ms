# Generating a Personal Access Token (PAT) for Zitadel APIs

To allow backend services (like the `listing-service`) to interact directly with Zitadel's Management and Auth APIs, we need a Machine User (Service Account) with the correct permissions.

This guide is based on the official Zitadel documentation: [Access ZITADEL APIs](https://zitadel.com/docs/guides/integrate/zitadel-apis/access-zitadel-apis)

## 1. Create a Machine User (Service Account)
1. Log in to the Zitadel Console.
2. Go to **Users** -> **Service Accounts**.
3. Click **New** and create a new User (enter user name and name of your choice).
4. Choose an access token type of **Bearer**.

## 2. Assign Organization Roles
The Machine User needs administrative privileges to read user details from the directory.

1. In the Zitadel Console, navigate to the **Organization** overview page.
2. Locate and click the **Add an Administrator** button (this is often a `+` icon near the top right of the organization details).
3. In the "Add an Administrator" modal that appears, select the Service Account you just created from the dropdown.
4. Check the box for **Org Owner Viewer** to grant the necessary read-only access, then click **Add** to save the assignment.

## 3. Generate the PAT
1. Go back to **Users** -> **Machine Users** and click on your newly created Machine User.
2. Scroll down to or click on the **Personal Access Tokens** tab.
3. Click **New** to generate a new PAT.
4. Give it an expiration date if desired, and click Save/Generate.
5. **Copy the generated token immediately!** You will not be able to see it again.

## 4. Use the PAT in your Environment
Take the copied token and add it to your service's environment variables. 

For example, in `backends/listing-service/.env`:
```env
ZITADEL_MACHINE_TOKEN=<your-copied-pat>
ZITADEL_ISSUER_URL=https://<your-zitadel-domain>
```

### Finding your `ZITADEL_ISSUER_URL`
The Issuer URL is the base domain of your Zitadel instance. 
- If you are using Zitadel Cloud, it usually looks like `https://<your-instance-name>.zitadel.cloud`.
- If you are self-hosting, it's your configured custom domain.
You can easily find this by looking at your browser's address bar while logged into the Zitadel Console (e.g., if you are at `https://mfe-msc.eu1.zitadel.cloud/ui/console/...`, your issuer URL is `https://mfe-msc.eu1.zitadel.cloud`).
