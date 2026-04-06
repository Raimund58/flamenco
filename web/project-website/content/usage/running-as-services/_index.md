---
title: Running as Services
weight: 10
---

Flamenco can be configured to operate in the background through system services. The configuration is different for each operating system, so this page will provide a very basic working example for each, so you can expand it later as you need.

## Linux

Linux has many different init systems, such as systemd, OpenRC, runit and others... For simplicity this guide will only cover systemd due to it being the most popular among all linux distros.

**Flamenco Manager**

1. Extract Flamenco Manager to your desired install location
2. For security purposes you can also create a user to run this service
3. Edit and save the code below to `/etc/systemd/system/flamenco-manager.service`
4. Run `sudo systemctl daemon-reload` to let the system know about the new file
6. Run `sudo systemctl enable --now flamenco-manager` to start it and make it start automatically on every boot

```ini
[Unit]
Description=Flamenco Manager
Documentation=https://flamenco.blender.org/
After=network.target

[Service]
Type=simple

ExecStart=/opt/flamenco/flamenco-manager
WorkingDirectory=/opt/flamenco

User=flamenco
Group=flamenco

Restart=on-failure
RestartSec=1s

EnvironmentFile=-/etc/default/locale

[Install]
WantedBy=multi-user.target
```

**Flamenco Worker**

```ini
[Unit]
Description=Flamenco Worker
After=shareddrive.mount

[Service]
Type=simple
CPUSchedulingPolicy=idle
Nice=19

WorkingDirectory=/home/username/.local/share/flamenco
ExecStart=/shareddrive/software/flamenco/flamenco-worker -manager http://10.11.12.13/ -restart-exit-code 47

User=flamenco
Group=flamenco

RestartPreventExitStatus=SIGUSR1 SIGUSR2
RestartForceExitStatus=47
Restart=on-failure
RestartSec=1s

EnvironmentFile=-/etc/default/locale

[Install]
WantedBy=multi-user.target
```