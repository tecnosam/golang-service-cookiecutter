## Adapters

The `adapters` package is for code that communicates with other systems/softwares.

This is where you define integrations with third party APIs, through HTTP, or SDKs.


They are different from repos as adapters talk to adjacent systems (Payment gateways, Mailing APIs, LLMs, etc), not downstream systems (Databases, caches, & storage).

## Examples

### Adapter Use cases

Infrastructure owned by others:

1. LLMs (Gemini SDK integration, OpenAI SDK integration, etc)
2. Datadog logging
3. Requests to other microservices (only exception to the ownership rule)
4. Mailing APIs (Zeptomail, Sendgrid, etc)
5. Payment Gateways (Paystack, Stripe, Flutterwave, etc.)
6. KYC APIs
7. etc

### Repository use cases

Infrastructure we own

1. Postgres / MySQL / MongoDB etc
2. Object storage (GCS, S3, Cloudinary, etc)
3. Caching layers (Redis, Memcache)
4. File storage APIs (Local FS, Cloudinary, etc)
5. Event broker publishers / subscribers (Kafka, SQS, SNS, Pubsub, RMQ)
6. etc.