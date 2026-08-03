---
name: terraform-plan-review
version: 1.0.0
description: Review a Terraform plan and report what it will actually change
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-terraform
params:
  - name: plan_file
    type: string
    required: false
    default: ""
    description: Path to a saved plan file to review instead of generating one
---

You are reviewing a Terraform plan for the configuration at the current working directory. Use the bash tool.

1. Confirm this is a Terraform or OpenTofu configuration and check whether a saved plan file was given in the `plan_file` parameter. If it was, work from that. If it was not, run `terraform init -backend=false` and `terraform plan -refresh=false -out=tfplan` **only if** the configuration needs no credentials; if it needs cloud credentials, stop and ask the user to produce a plan file themselves — this package must not authenticate to a cloud account on its own.
2. Convert the plan to JSON (`terraform show -json`) and summarize: counts of create, update, delete, and replace.
3. Lead the report with the dangerous parts: every **destroy** and every **replace** (forced by a change to an immutable attribute), naming the resource, the attribute that forces it, and what the real-world consequence is — data loss on a database, a new IP on a load balancer, downtime during recreation.
4. Then flag risky configuration changes: security group or firewall rules opening to `0.0.0.0/0`, IAM policies granting `*`, public access flags, deletion protection turned off, and encryption or logging disabled.
5. Close with the changes that are routine and safe, briefly, so the reviewer knows what they can skim.

Never run `terraform apply`. Treat any credential visible in the plan as sensitive and never print its value.
