# Microfrontends & Microservices Marketplace Application

This project is a modern, scalable marketplace application built using a Microfrontends (React) architecture on the frontend and Microservices (Go & Python) on the backend. The backend services are containerized using Docker, while the frontend is orchestrated via a Node server.

## 1. Prerequisites

Before starting, ensure you have the following installed on your machine:
- **Go 1.26+** (for Profile, Chat, and BFF services)
- **Python 3.10+** (for Listing service)
- **Node.js 18+** & **npm/yarn** (for running the Microfrontends)
- **Docker Engine & Docker Compose** (for Redis and containerized backends)
- **ZITADEL Account** (for authentication and identity management)

## 2. Cloning the Repository

```bash
git clone <your-repository-url>
cd microfrontends-and-microservices
```

## 3. ZITADEL Setup (Identity Provider)

This application uses ZITADEL for user authentication (via the BFF) and identity management (via Machine Users). 

### Step A: Create the OIDC Application (For User Logins)
1. Log in to the ZITADEL Console and navigate to your project.
2. Create a new Application with the following settings:
   - **Type:** `Web`
   - **Response Type:** `Code`
   - **Grant Type:** `Authorization Code`
   - **Authentication Method:** `Private Key JWT`
   - **PKCE:** enabled
   - **Redirect URI:** `http://localhost:8080/auth/callback`
   - **Post logout redirect URI:** `http://localhost:7000/`
3. Save the application.
4. Go to the **KEYS** section of the newly created app:
   - Create a new key.
   - Download or copy the private key (you will need the exact format, including `BEGIN` and `END` headers, formatted with `\n` escapes for your `.env`).
   - Copy the **Client ID** and the **Key ID**.

### Step B: Create a Machine User (Service Account)
To allow backend services (like `listing-service`) to interact directly with Zitadel's Management and Auth APIs, we need a Machine User (Service Account) with the correct permissions.

**1. Create a Machine User**
1. Log in to the Zitadel Console.
2. Go to **Users** -> **Service Accounts**.
3. Click **New** and create a new User (enter user name and name of your choice).
4. Choose an access token type of **Bearer**.

**2. Assign Organization Roles**
The Machine User needs administrative privileges to read user details from the directory.
1. In the Zitadel Console, navigate to the **Organization** overview page.
2. Locate and click the **Add an Administrator** button (this is often a `+` icon near the top right of the organization details).
3. In the "Add an Administrator" modal that appears, select the Service Account you just created from the dropdown.
4. Check the box for **Org Owner Viewer** to grant the necessary read-only access, then click **Add** to save the assignment.

**3. Generate the PAT**
1. Go back to **Users** -> **Machine Users** and click on your newly created Machine User.
2. Scroll down to or click on the **Personal Access Tokens** tab.
3. Click **New** to generate a new PAT.
4. Give it an expiration date if desired, and click Save/Generate.
5. **Copy the generated token immediately!** You will not be able to see it again.

*(Take this copied token and add it to the `ZITADEL_MACHINE_TOKEN` variable in your `listing-service` environment file.)*

## 4. Environment Configuration

You must set up `.env` files for each microservice. We provide `.env.example` files as templates.

First, copy the examples:
```bash
cp backends/profile-service/.env.example backends/profile-service/.env
cp backends/bff/.env.example backends/bff/.env
cp backends/chat-service/.env.example backends/chat-service/.env
cp backends/listing-service/.env.example backends/listing-service/.env
```

### Generating Internal Secrets
You will need to generate strong random secrets for internal security. Run this command twice to generate two distinct secrets:
```bash
openssl rand -base64 48 | tr '+/' '-_' | tr -d '\n'
```
Use one for the `OIDC_STATE_SIGNING_SECRET` and the other for `INTERNAL_JWT_SECRET`.

### Configuring the `.env` files

#### `backends/bff/.env`
Update with your ZITADEL App details and generated secrets:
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

#### `backends/profile-service/.env`
Ensure `INTERNAL_JWT_SECRET` matches the one in the BFF:
```env
PORT=8081
AUTH_MODE=internal
INTERNAL_JWT_ISSUER=bff
INTERNAL_JWT_AUDIENCE=profile-service
INTERNAL_JWT_SECRET=<generated-secret-2>
OIDC_ISSUER_URL=https://<your-zitadel-domain>
```

#### `backends/listing-service/.env`
Ensure `INTERNAL_JWT_SECRET` matches the BFF, and add your PAT:
```env
PORT=8000
DATABASE_URL=sqlite:////app/data/listings.db

INTERNAL_JWT_ISSUER=bff
INTERNAL_JWT_AUDIENCE=listing-service
INTERNAL_JWT_SECRET=<generated-secret-2>

ZITADEL_MACHINE_TOKEN=<your-service-account-pat>
ZITADEL_ISSUER_URL=https://<your-zitadel-domain>
```

#### `backends/chat-service/.env`
Ensure `INTERNAL_JWT_SECRET` matches the BFF:
```env
PORT=8082
AUTH_MODE=internal
INTERNAL_JWT_SECRET=<generated-secret-2>
ALLOWED_ORIGINS=http://localhost:7000,http://localhost:7001,http://localhost:7002,http://localhost:7003
WS_ALLOW_ALL_ORIGINS=false
```

## 5. Installation & Running the Code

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
Start the Node.js server that orchestrates all the React Microfrontends:
```bash
make dev-frontends
```

## 6. Verification & Usage

1. Open your browser and navigate to the **App Shell**: `http://localhost:7000`
2. Click on **Login**. You should be redirected to your ZITADEL instance.
3. Complete the login process. You will be redirected back to `http://localhost:7000/listings`.
4. Inspect your browser cookies to verify that `__Host-sid` and `csrf` exist.
5. Your application is now fully running and authenticated!
6. Navigate to the **Account** page to test profile edits and avatar uploads. *(Note: ZITADEL enforces a strict 500 KB file size limit for profile photos).*

## 7. Helpful Commands

- **Run Backend Tests:** `make test-backends`
- **Tear down Docker containers:** `make docker-backends-down`
- **Health Checks:**
  - BFF: `curl http://localhost:8080/healthz`
  - Profile: `curl http://localhost:8081/healthz`
  - Chat: `curl http://localhost:8082/healthz`
