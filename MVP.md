# MVP Specification - Diagram2IaC (Go)
## 1. Overview
Diagram2IaC is a visual tool that allows users to design cloud infrastructure (AWS) through interactive diagrams. The platform automatically translates these visual components into Infrastructure as Code (Terraform) and deploys it.

## 2. Data Hierarchy
The system is organized into two primary levels:

Projects: High-level logical containers. A user can own multiple projects (e.g., "Production Infra", "QA Environment").

Diagrams: The visual canvas. Each project can contain one or multiple diagrams.

## 3. User Flow (Use Cases)
Creation: The user creates a new Project and, within it, a new Diagram.

Design: The user drags and drops elements (nodes) onto the diagram canvas. Clicking on a specific element (e.g., an S3 bucket) opens a configuration panel with 4-5 basic properties (e.g., Bucket Name, Region, Versioning, Public Access).

Validation: The user clicks the "Validate" button. The Go API parses the diagram's JSON payload, verifies logical connections (e.g., ensuring a database is within a valid subnet), and checks that all mandatory fields are populated. If successful, the diagram transitions to a Validated state.

Generation & Deployment (Create Infrastructure): The user clicks "Create Infrastructure".

The Go API translates the validated diagram data into Terraform code (.tf files).

The API executes the Terraform deployment command internally (terraform apply).

Terraform securely communicates with AWS to provision the physical resources.

## 4. MVP Scope
To ensure a feasible and rapid development cycle, the MVP will strictly support AWS and a highly limited subset of resources:

Amazon S3: Storage bucket (Properties: Name, Region, ACL).

Amazon EC2: Compute instance (Properties: Name, AMI, Instance Type).

(Optional) VPC: Basic networking to connect instances.

## 5. Technical Architecture
Backend: Go (standard net/http routing).

IaC Engine: HashiCorp Terraform (AWS Provider).

Database: PostgreSQL (for persisting Project states, Diagram JSON payloads, and configurations).