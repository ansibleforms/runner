# AnsibleForms RTE Runner

[![CI](https://img.shields.io/github/actions/workflow/status/ansibleforms/runner/ci.yml?branch=main&label=CI)](https://github.com/ansibleforms/runner/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-blue)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-ansibleforms.com-informational)](https://ansibleforms.com)

The Runner that runs the playbooks and workflows of an [AnsibleForms](https://github.com/ansibleforms/ansibleforms) controller, written in Go.
It joins the controller and runs each job it is handed in a container of its own, on Docker, Podman or Kubernetes.

The [AnsibleForms Installer](https://github.com/ansibleforms/installer) sets it up: run it on a Linux server and choose the Runner role.

```bash
curl -fsSL https://ansibleforms.com/install | sh
```

## Features

The controller decides what runs and where; the Runner runs it, each job apart, and keeps nothing it does not need.

- **Two ways to join:** dials the controller, or is dialed by it when it can be reached
- **Joins with a token:** a join token approves it at once, else an admin approves it
- **A container per job:** each job runs in a fresh container of `RTE_IMAGE`, removed once it ends
- **Docker, Podman or Kubernetes:** through their API, a pod per job on Kubernetes
- **Runs ansible-core:** every playbook, with its inventory, credentials, limit and extra vars
- **Live output:** every line reaches the controller's job as it runs, its secrets masked
- **Pause and resume:** a playbook holds before its next task, or starts again from its checkpoints
- **Survives a restart:** a restarted Runner finds its jobs' containers and reads on where it stopped
- **Survives a drop:** what the controller did not store yet is sent again after a reconnect
- **One small binary:** no Node.js, no Python: the jobs' image brings ansible-core

## How it works

The controller hands each job to a Runner, its files and credentials sealed for it, and the Runner runs it in a container of its own.
It writes the job on the container's stdin and reads its output from the container's logs: nothing is shared on the network or a disk,
and aborting a job just stops its container. A pause or a resume reaches the job on its stdin on Kubernetes, and through an exec of the Runner's control command on Docker and Podman.

A Runner joins its controller in one of two modes (`RTE_MODE`):

| Mode | How it joins |
|---|---|
| `outbound` (default) | It dials the controller: no port to open on the Runner's side |
| `inbound` | The controller dials it, for a Runner the controller can reach |

## The AnsibleForms ecosystem

The repositories that make up AnsibleForms:

| Repository | Description |
| ---------- | ----------- |
| [controller](https://github.com/ansibleforms/ansibleforms) | The Controller: self-service forms, Designer, REST API and jobs |
| [installer](https://github.com/ansibleforms/installer) | Installs or upgrades a Controller, Runner or Builder in one command |
| [docker](https://github.com/ansibleforms/docker) | Docker Compose setup for the Controller, with MySQL and samples |
| [helm-charts](https://github.com/ansibleforms/helm-charts) | Helm chart for the Controller and its database on Kubernetes |
| [runner](https://github.com/ansibleforms/runner) | The Runner: runs the Controller's playbooks and workflows in containers |
| [builder](https://github.com/ansibleforms/builder) | The Builder: builds the Ansible execution environments |
| [rte](https://github.com/ansibleforms/rte) | Ready-made Ansible execution environments (RTE): base, core and full |
| [website](https://github.com/ansibleforms/website) | Source of the documentation at ansibleforms.com |

## Contributing

Contributions are welcome. Start with these files:

- [CONTRIBUTING.md](CONTRIBUTING.md): how to build and test it, the socket contract, and how it is released
- [CHANGELOG.md](CHANGELOG.md): the changes in every release
- [SECURITY.md](SECURITY.md): how to report a security issue

## License

[GPL-3.0](LICENSE).
