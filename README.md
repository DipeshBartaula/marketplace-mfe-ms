# Microfrontends & Microservices Marketplace Application

This project is a modern, scalable marketplace application built using a Microfrontends (React, Vue and Svelte) architecture on the frontend and Microservices (Go & Python) on the backend. The backend services are containerized using Docker, while the frontend is orchestrated via a Node server.

## Documentation

- [Current architecture](docs/ARCHITECTURE-V2.md)
- [Integration guide: adding microfrontends and backend services](docs/INTEGRATION-GUIDE.md)
- [BFF gateway guide](docs/BFF-GATEWAY.md)

---

## 1. Prerequisites if running locally but if for demo we will have docker so you can skip this.

Before starting, ensure you have the following installed on your machine:
- **Go 1.26+** (for Profile, Chat, and BFF services)
- **Python 3.10+** (for Listing service)
- **Node.js 18+** & **npm/yarn** (for running the Microfrontends)
- **Docker Engine & Docker Compose** (for Redis and containerized backends)
- **ZITADEL Account** (for authentication and identity management)

---

## 2. Cloning the Repository

First, clone the codebase and enter the root directory:
```bash
git clone git@git-ce.rwth-aachen.de:sahaj-bikram.malla/microfrontends-and-microservices.git
cd microfrontends-and-microservices
```

---

## 3. Environment Setup (First Steps)

Before we can run any code, we must set up the environment variables (`.env` files) for all backend microservices.

### Step 3.1: Copy Template Files
First, duplicate the provided `.env.example` templates into your actual `.env` files. Run these commands from the root of the project:

```bash
cp backends/profile-service/.env.example backends/profile-service/.env
cp backends/bff/.env.example backends/bff/.env
cp backends/chat-service/.env.example backends/chat-service/.env
cp backends/listing-service/.env.example backends/listing-service/.env
```

Now you have four empty `.env` files that need to be populated. The rest of this guide will explain exactly what values to generate and which `.env` files to paste them into.

# Step 3.1.1: 
Use the existing demo keys if you want to skip the setup of Zitadel but if you want to setup Zitadel then continue from 3.2.
If you want to use the demo keys provided in .env.example then you can skip the steps below and directly go to step 6. 


### Step 3.2: Generate Internal Security Secrets
You need to generate two distinct, strong random secrets for internal security. Run this command twice in your terminal to generate two different 48-character strings:
```bash
openssl rand -base64 48 | tr '+/' '-_' | tr -d '\n'
```

* **Secret 1 (State Signing):** 
  - Paste this into **`backends/bff/.env`** as the value for `OIDC_STATE_SIGNING_SECRET`.
* **Secret 2 (Internal JWT):** 
  - This secret **MUST** be identical across four different services. Paste the exact same string into:
    - **`backends/bff/.env`** (as `INTERNAL_JWT_SECRET`)
    - **`backends/profile-service/.env`** (as `INTERNAL_JWT_SECRET`)
    - **`backends/chat-service/.env`** (as `INTERNAL_JWT_SECRET`)
    - **`backends/listing-service/.env`** (as `INTERNAL_JWT_SECRET`)

---

## 4. ZITADEL Setup (Identity Provider)

This application uses ZITADEL for user authentication (via the BFF) and identity management. We need to create an App for logins, and a Machine User for backend tasks.

### Step 4.0: Setting up your ZITADEL

1. After verifying your account with passkey or auth, you will see the initial instance creation screen.
![Initial instance creation](docsimages/ss7.png)
2. Go to your instance and click on the **manage** button of your newly created instance, which will launch a management console for that instance in a new tab.
![Manage instance](docsimages/ss8.png)
3. In the management console, go to the **Projects** tab and create a new project.
![Create new project](docsimages/ss9.png)
4. Create a new application in the project and set the type of application to **Web**.
![Web application type](docsimages/ss10.png)
5. Set the authentication type to **PKCE**.
![PKCE auth type](docsimages/ss11.png)
6. Set the **Redirect URI** to `http://localhost:8080/auth/callback` and the **Post logout redirect URI** to `http://localhost:7000/`. Make sure to turn **Development mode** on.
![Redirect URIs and Development mode](docsimages/ss12.png)
7. Review the overall settings and confirm the application creation.
![Overall settings](docsimages/ss13.png)
8. Once created, you will be shown the client credentials. Copy the **Client ID**.
![Client credentials](docsimages/ss14.png)
9. Finally, go to the project settings and allow the registration of new users.
![Allow user registration](docsimages/ss15.png)

### Step 4.1: Configure the ZITADEL Issuer URL
Find your **Issuer URL** (the base domain of your Zitadel instance, e.g., `https://<your-instance-name>.zitadel.cloud` or your custom domain).

![ZITADEL Issuer URL](docsimages/ss1.png)

- Paste this URL into **`backends/bff/.env`** as `OIDC_ISSUER_URL`.
- Paste this URL into **`backends/profile-service/.env`** as `OIDC_ISSUER_URL`.
- Paste this URL into **`backends/listing-service/.env`** as `ZITADEL_ISSUER_URL`.

### Step 4.2: Adding Client ID and Keys
1. In the Newly created app change the OIDC to **Private JWT Keys** 
![ZITADEL OIDC change](docsimages/ss16.png)
2. Create new key and download json file and copy the following details and distribute them as follows:
![ZITADEL keys](docsimages/ss17.png)
   - Copy the **Client ID** and paste it into **`backends/bff/.env`** as `OIDC_CLIENT_ID`.
   - Copy the **Key ID** and paste it into **`backends/bff/.env`** as `OIDC_PRIVATE_KEY_ID`.
   - Copy the **Private Key text** from the json file (including the `-----BEGIN RSA PRIVATE KEY-----` and `-----END RSA PRIVATE KEY-----` headers, formatted on a single line with `\n` escapes) and paste it into **`backends/bff/.env`** as `OIDC_PRIVATE_KEY`.
![ZITADEL OIDC App keys](docsimages/ss3.png)

### Step 4.3: Create a Machine User (For Backend Admin Tasks)
To allow the backend `listing-service` to interact directly with Zitadel's Management APIs, we need a Machine User (Service Account).

1. In the Zitadel Console, go to **Users** -> **Service Accounts**.
2. Click **New** and create a new User (enter user name and name of your choice).
3. Choose an access token type of **Bearer**.
![ZITADEL Machine User](docsimages/ss4.png)
4. Navigate to your **Organization** overview page.
5. Locate and click the **Add an Administrator** button (this is often a `+` icon near the top right of the organization details).
6. In the modal that appears, select the Service Account you just created.
7. Check the box for **Org Owner Viewer** to grant the necessary read-only access, then click **Add** to save.
![ZITADEL machine user administrator](docsimages/ss5.png)
8. Go back to **Users** -> **Service Accounts** and click on your newly created Machine User.
9. Scroll down to the **Personal Access Tokens** tab and click **New**.
10. Give it an expiration date if desired, and click Save/Generate.
11. **Copy the generated PAT immediately!** 
    - Paste this PAT into **`backends/listing-service/.env`** as `ZITADEL_MACHINE_TOKEN`.
![ZITADEL Machine User PAT](docsimages/ss6.png)

---

## 5. Final Check: Environment Variables

At this point, you have filled in all the blanks. For reference, here is what your four files should look like when fully configured:

<details>
<summary><b>Click to expand: backends/bff/.env</b></summary>

```env
PORT=8080
OIDC_ISSUER_URL=https://<your-zitadel-domain>
OIDC_CLIENT_ID=<your-app-client-id>
OIDC_TOKEN_AUTH_METHOD=private_key_jwt
OIDC_PRIVATE_KEY_ID=<your-app-key-id>
OIDC_PRIVATE_KEY="-----BEGIN RSA PRIVATE KEY-----\n...\n-----END RSA PRIVATE KEY-----"
OIDC_REDIRECT_URL=http://localhost:8080/auth/callback
OIDC_POST_LOGOUT_REDIRECT_URL=http://localhost:7000/
OIDC_STATE_SIGNING_SECRET=<generated-secret-1>
OIDC_SCOPE="openid profile email offline_access urn:zitadel:iam:org:project:id:zitadel:aud"

SESSION_IDLE_TTL=30m
SESSION_ABSOLUTE_TTL=24h
SESSION_COOKIE_SECURE=false # Set to true if using HTTPS
DEFAULT_RETURN_TO=http://localhost:7000/listings

ALLOWED_ORIGINS=http://localhost:7000,http://localhost:7001,http://localhost:7002,http://localhost:7003
REDIS_ADDR=localhost:6379

PROFILE_SERVICE_BASE_URL=http://localhost:8081
LISTING_SERVICE_BASE_URL=http://localhost:8000
CHAT_SERVICE_BASE_URL=http://localhost:8082
INTERNAL_JWT_ISSUER=bff
INTERNAL_JWT_SECRET=<generated-secret-2>

HTTP_CLIENT_TIMEOUT=5s
```
</details>

<details>
<summary><b>Click to expand: backends/profile-service/.env</b></summary>

```env
PORT=8081
AUTH_MODE=internal
INTERNAL_JWT_ISSUER=bff
INTERNAL_JWT_AUDIENCE=profile-service
INTERNAL_JWT_SECRET=<generated-secret-2>
OIDC_ISSUER_URL=https://<your-zitadel-domain>
```
</details>

<details>
<summary><b>Click to expand: backends/listing-service/.env</b></summary>

```env
PORT=8000
DATABASE_URL=sqlite:////app/data/listings.db

INTERNAL_JWT_ISSUER=bff
INTERNAL_JWT_AUDIENCE=listing-service
INTERNAL_JWT_SECRET=<generated-secret-2>

ZITADEL_MACHINE_TOKEN=<your-service-account-pat>
ZITADEL_ISSUER_URL=https://<your-zitadel-domain>
```
</details>

<details>
<summary><b>Click to expand: backends/chat-service/.env</b></summary>

```env
PORT=8082
AUTH_MODE=internal
INTERNAL_JWT_SECRET=<generated-secret-2>
ALLOWED_ORIGINS=http://localhost:7000,http://localhost:7001,http://localhost:7002,http://localhost:7003
WS_ALLOW_ALL_ORIGINS=false
```
</details>

---

## 6. Installation & Running the Code

### Running Backends via Docker (Recommended)
You can run all microservices and their dependencies (like Redis) effortlessly using Docker:
```bash
make docker-backends-up
```
*(To stop the backend services later, run `make docker-backends-down`)*

**Alternative:** To run backend microservices independently without Docker:
- `make dev-backends` (Runs Profile, Listing, BFF, and Chat concurrently locally. *Note: Listing service requires a python `venv` to be configured first*).
- `make dev-profile`, `make dev-listing`, `make dev-bff`, `make dev-chat` (Run standalone)

### Running Frontends
First do `npm install` in every microfrontend and then Start the Node.js server that orchestrates all the Microfrontends:
```bash
make dev-frontends
```

---

## 7. Verification & Usage

1. Open your browser and navigate to the **App Shell**: `http://localhost:7000`
2. Click on **Login**. You should be redirected to your ZITADEL instance.
3. Complete the login process. You will be redirected back to `http://localhost:7000/listings`.
4. Inspect your browser cookies to verify that `__Host-sid` and `csrf` exist.
5. Your application is now fully running and authenticated!
6. Navigate to the **Account** page to test profile edits and avatar uploads. *(Note: ZITADEL enforces a strict 500 KB file size limit for profile photos).*

---

## 8. Helpful Commands

- **Run Backend Tests:** `make test-backends`
- **Tear down Docker containers:** `make docker-backends-down`
- **Health Checks:**
  - BFF: `curl http://localhost:8080/healthz`
  - Profile: `curl http://localhost:8081/healthz`
  - Chat: `curl http://localhost:8082/healthz`
