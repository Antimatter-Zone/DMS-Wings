# DMS Wings

This is the maintained Antimatter-Zone DarkMatterServers fork of Pterodactyl Wings. Version `1.13.6-dms.1` reconciles upstream `v1.13.6` with all five patches from deployed `1.13.5-dms.3`. These retain fail-closed exact-UUID shared NVIDIA GPU assignment, cached telemetry, managed networks and resource no-op preservation. Unassigned servers keep the upstream runtime path.

The vendored runtime is reproducible from the pinned upstream commit and the
ordered patch series under [`dms/patches`](./dms/patches). Both pristine
upstream files and the complete replayed result have explicit manifests; see
[`UPSTREAM.md`](./UPSTREAM.md) before refreshing the fork.

`1.13.5-dms.3` avoids replaying unchanged Docker resource limits during startup
or Panel synchronization. This preserves effective cgroup overrides when the
Docker metadata already matches the requested limits. Genuine limit changes
still use the existing live-update path. CPU burst policy is reconciled
separately, so enabling, disabling or changing burst alone still takes effect;
an already-correct burst value is not rewritten. A real resource update can
still reapply the configured swap policy. This does not change Panel limits or
repair a cgroup override that was already reset before the upgrade.
On cgroup v1, explicit OOM policy keeps the previous update path because live
OOM-disable changes are not reliably represented in Docker HostConfig.
On cgroup v2, Docker discards both OOM-disable flag values; neither value causes
an otherwise redundant resource update. This includes a requested `true` flag
with the `null` HostConfig value returned by Docker.

## DMS navigation

- [Fork provenance and refresh procedure](./UPSTREAM.md)
- [DMS changelog](./DMS_CHANGELOG.md)
- [DMS image build and verification](./dms/BUILD.md)
- [Pinned DMS Dockerfile](./Dockerfile.dms)

This standalone repository is the AMZ source boundary. Historical monorepo
source is retained as provenance; its old defaults are not a deployment input.
The root `Dockerfile` remains unchanged upstream provenance. DMS builds select
`Dockerfile.dms` and an exact reviewed revision. Upstream workflows are archived
under `dms/upstream-workflows`, outside the active workflow path.

GPU targets and headroom are advisory. Wings does not enforce VRAM quotas, schedule admission, preempt workloads, or terminate containers on pressure. A missing runtime, missing device, stale UUID, or stale telemetry fails only the assigned server's start.

---

<p align="center">
  <a href="https://pterodactyl.io">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset=".github/assets/logo-dark.svg">
      <img alt="Pterodactyl" src=".github/assets/logo-light.svg" height="72">
    </picture>
  </a>
</p>

![Discord](https://img.shields.io/discord/122900397965705216?label=Discord&logo=Discord&logoColor=white)
![GitHub Releases](https://img.shields.io/github/downloads/pterodactyl/wings/latest/total)
[![Go Report Card](https://goreportcard.com/badge/github.com/pterodactyl/wings)](https://goreportcard.com/report/github.com/pterodactyl/wings)

# Pterodactyl Wings

Wings is Pterodactyl's server control plane, built for the rapidly changing gaming industry and designed to be
highly performant and secure. Wings provides an HTTP API allowing you to interface directly with running server
instances, fetch server logs, generate backups, and control all aspects of the server lifecycle.

In addition, Wings ships with a built-in SFTP server allowing your system to remain free of Pterodactyl specific
dependencies, and allowing users to authenticate with the same credentials they would normally use to access the Panel.

## Pterodactyl v2 is coming soon

Wings is stable and remains the daemon for Pterodactyl: the same Wings is used with the upcoming Panel v2.

[![Watch: Introducing Pterodactyl v2](.github/assets/v2-video.jpg)](https://www.youtube.com/watch?v=1ER4kv0jVEU)

## Sponsors

I would like to extend my sincere thanks to the following sponsors for helping fund Pterodactyl's development.
[Interested in becoming a sponsor?](https://github.com/sponsors/pterodactyl)

| Company                                                                           | About                                                                                                                                                                                                                                           |
|-----------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [**Buildurly**](https://buildurly.com/)                                           | Buildurly is a hardware procurement company. They deliver tailored, enterprise-grade hardware solutions designed around your unique needs. From sourcing to delivery, Buildurly's white-glove service ensures a seamless, worry-free, professional experience.                                                                                                                                          |
| [**Hosturly**](https://hosturly.com/)                                             | Hosturly is an enterprise hosting provider. They provide cost-effective, high-performance, and reliable services, including VPS, Web, Dedicated, and Colocation.                                                                                |
| [**indifferent broccoli**](https://indifferentbroccoli.com/)                      | indifferent broccoli is a game server hosting and rental company. With them, you get top-notch computer power for your gaming sessions. They destroy lag, latency, and complexity--letting you focus on the fun stuff.                         |
| [**Infraly, LLC**](https://infraly.co/)                                           | Infraly is an infrastructure company powering the next generation of online services. Through their brands, Infraly delivers cutting-edge solutions across multiple markets. Their vertically integrated approach provides unmatched performance, scalability, and reliability, giving our customers full control.                                                                                     |
| [**MineStrator**](https://minestrator.com/)                                       | MineStrator is a game server hosting provider. Looking for the most high-end French hosting company for your Minecraft server? More than 24,000 members on our Discord trust us. Give us a try!                                                |
| [**Physgun**](https://physgun.com/)                                               | Physgun is a game server hosting provider. Most providers rent rack space and rebrand a panel. At Physgun, they engineer the performance, write the features, and staff the support. Physgun truly is game hosting perfected!                   |
| [**WISP**](https://wisp.gg/)                                                      | WISP is an industry-leading SaaS platform for game server management, designed for hosting companies, gaming organizations, and enthusiasts. WISP combines modern, intuitive interfaces with powerful tools, making server deployment and administration seamless, scalable, and efficient.

## Documentation

* [Panel Documentation](https://docs.pterodactyl.io/v1/panel/getting-started)
* [Wings Documentation](https://docs.pterodactyl.io/v1/wings/)
* [Community Guides](https://docs.pterodactyl.io/v1/guides/panel-installation/debian)
* Or, get additional help [via Discord](https://discord.gg/pterodactyl)

## Reporting Issues

Please use the [pterodactyl/panel](https://github.com/pterodactyl/panel) repository to report any issues or make
feature requests for Wings. In addition, the [security policy](https://github.com/pterodactyl/panel/security/policy) listed
within that repository also applies to Wings.
