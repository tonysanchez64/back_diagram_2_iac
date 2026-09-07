# MVP Specification - Diagram2IaC (Go)
## 1. Overview
Diagram2IaC is a visual tool that allows users to design AWS infrastructure through interactive diagrams. The current provider adapter translates the diagram into an AWS CloudFormation template and deploys it.

## 2. Data Hierarchy
The system is organized into two primary levels:

Projects: High-level logical containers. A user can own multiple projects (e.g., "Production Infra", "QA Environment").

Diagrams: The visual canvas. Each project can contain one or multiple diagrams.

## 3. User Flow (Use Cases)
Creation: The user creates a new Project and, within it, a new Diagram.

Design: The user drags and drops elements (nodes) onto the diagram canvas. Clicking on a resource opens a configuration panel with its deployable properties.

Validation: The user clicks the "Validate" button. The Go API parses the diagram's JSON payload, verifies logical connections (e.g., ensuring a database is within a valid subnet), and checks that all mandatory fields are populated. If successful, the diagram transitions to a Validated state.

Generation & Deployment (Create Infrastructure): The user clicks "Create Infrastructure".

The Go API translates the validated diagram data into an AWS CloudFormation template.

The API creates the deterministic AWS CloudFormation stack when it does not exist and updates it when it already exists.

CloudFormation provisions the physical AWS resources.

## 4. MVP Scope
To ensure a feasible and rapid development cycle, the MVP will strictly support AWS and a highly limited subset of resources:

Amazon VPC: Basic networking boundary (Property: CIDR block).

Amazon Subnet: Network segment attached to a VPC (Property: CIDR block).

Amazon Security Group: Security boundary attached to a VPC.

Amazon EC2: Compute instance (Properties: AMI, Instance Type).

## 5. Technical Architecture
Backend: Go (standard net/http routing).

IaC Engine: AWS CloudFormation.

Deployment providers are isolated behind the backend deployer interface. Deployment IDs, status, reasons, and logs are normalized before they reach the frontend so another engine can be added without coupling the UI to CloudFormation response formats.

Database: PostgreSQL (for persisting Project states, Diagram JSON payloads, and configurations).
