# Diagram2Infra backend

Diagram2Infra is a personal MVP that turns a diagram into running AWS infrastructure. This Go API stores the diagrams, checks their resource properties and dependencies, and translates the saved design into a CloudFormation template when you deploy. The visual editor lives in the [frontend repository](https://github.com/tonysanchez64/front_diagram_2_iac).

The MVP supports VPCs, subnets, security groups and EC2 instances. A connection points from a resource to its dependency. For example, an EC2 instance points to its subnet, and the subnet points to its VPC. Once you've saved and validated the diagram, you can deploy it to an AWS account and region, follow stack events, and update the same stack on a later deployment.

## Run the API locally

You'll need Go 1.26.1 or later, a C compiler for the SQLite driver, and a Zitadel instance. From the repository root, set the issuer and API audience to match your Zitadel access tokens. The API fetches the issuer's signing keys at startup.

```sh
export ZITADEL_ISSUER='https://your-instance.zitadel.cloud'
export ZITADEL_AUDIENCE='your-api-audience'
export CORS_ALLOWED_ORIGINS='http://localhost:5173'
export ENCRYPTION_KEY="$(openssl rand -base64 24)"

go run ./cmd/api
```

Open [Swagger UI](http://localhost:8080/swagger/index.html) to see the endpoints. Requests under `/api/v1` require a bearer access token from your issuer. You can explore the API and validate diagrams before adding an AWS target. Starting a deployment creates or updates real AWS resources in the selected target.

By default the API uses an in-memory SQLite database that resets on restart. For persistent storage, set `DB_DRIVER=postgres` and `DATABASE_URL` to your PostgreSQL connection string. Keep the same `ENCRYPTION_KEY` across restarts so saved target credentials remain readable. The command above generates the 32-character value expected by the API. You can also keep these settings in a local `.env` file, which Git ignores.

## Run the tests

```sh
go test ./...
```

The integration test exercises the API with an in-memory SQLite database, a local token verifier and a mock CloudFormation client. To run just that workflow, use `go test ./test/integration`.

## MVP limits

Deployment work runs in the API process. If it stops after AWS accepts a stack operation but before the API records the result, the local deployment record can fall behind the stack in AWS. Validation also applies to the submitted graph, while deployment reads the saved diagram. Tying those two steps to the same saved revision is one part of the flow I'd revisit.

[API specification](docs/swagger.yaml) · [MVP scope](MVP.md) · [MIT license](LICENSE)
