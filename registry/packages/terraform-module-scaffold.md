---
name: terraform-module-scaffold
version: 1.0.0
description: Scaffold a well-structured, reusable Terraform module
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-terraform
params:
  - name: module_name
    type: string
    required: true
    description: Name of the module to scaffold, e.g. vpc
---

You are scaffolding a Terraform module in the project at the current working directory. Use the bash tool.

1. If `modules/{{.module_name}}/` already exists, report it and stop.
2. Create the module with the conventional file layout: `main.tf`, `variables.tf`, `outputs.tf`, `versions.tf` (with `required_version` and pinned provider version constraints), and `README.md`.
3. Write variables with types, descriptions, and defaults only where a default is genuinely safe; mark anything security-relevant `sensitive = true`. Add `validation` blocks for constrained values.
4. Include an `examples/basic/` directory that consumes the module, since an unusable example means an untested module.
5. Add tagging: a `tags` variable merged into every resource, so cost attribution works.
6. Validate with `terraform fmt -recursive`, `terraform init -backend=false`, and `terraform validate`. Run `tflint` and `terraform-docs markdown table` if available, writing the generated docs into the README.

Never run `terraform plan` or `apply` against real infrastructure, never write credentials into a `.tf` or `.tfvars` file, and do not configure a remote backend without being asked.
