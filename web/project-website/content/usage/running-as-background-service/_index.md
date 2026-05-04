---
title: Running as Background Service
weight: 10
---

Flamenco can be configured to run in the background through system services.
The service configuration is different for each operating system. This page will
guide you through a basic working example for each. From there, you can expand
it as needed.

{{< hint type=info >}}

**macOS and Windows:** Service configuration guides for these platforms are going
to be included later.

{{< /hint >}}

Please refer to the [Quickstart]({{< ref "usage/quickstart" >}}) if you haven't
already downloaded and set up Flamenco.

## Linux

Linux has many different init systems, such as systemd, OpenRC, runit and others.
For simplicity this guide will only cover **systemd**, as it is widely used across
all popular linux distributions.

### Flamenco Worker

1. Copy the **flamenco-worker** binary to your shared storage or to your preferred
install location:

   ```bash
   cp flamenco-worker /mnt/shared
   ```

   {{< hint type=tip >}}

   Keeping the worker binary on a shared storage simplifies [Upgrading]({{< ref "usage/upgrading" >}}),
   as you would only need to replace the binary in a single place.

   {{< /hint >}}

2. Create or use a dedicated **non-privileged user** to run the service:

   ```bash
   sudo useradd --system --user-group --create-home flamenco
   ```

   Then create the flamenco local data directory:

   ```bash
   sudo -u flamenco mkdir -p /home/flamenco/.local/share/flamenco
   ```

   {{< hint type=note >}}

   If using a different user, replace `-u flamenco` and  `/home/flamenco/` with
   that user’s name and home directory.

   {{< /hint >}}

3. Create the systemd unit file:

   ```bash
   sudo tee /etc/systemd/system/flamenco-worker.service <<EOT
   [Unit]
   Description=Flamenco Worker
   RequiresMountsFor=/mnt/shared

   [Service]
   ExecStart=/mnt/shared/flamenco-worker -restart-exit-code 47
   WorkingDirectory=/home/flamenco/.local/share/flamenco

   User=flamenco
   Group=flamenco

   RestartPreventExitStatus=SIGUSR1 SIGUSR2
   RestartForceExitStatus=47
   Restart=on-failure
   RestartSec=1s

   [Install]
   WantedBy=multi-user.target
   EOT
   ```

   Update the following fields as needed:

   - **`RequiresMountsFor=`** Path to your shared storage mount.

   - **`ExecStart=`** Full path to the `flamenco-worker` binary.

   - **`WorkingDirectory=`** Path to flamenco local data directory inside the user home directory.

   - **`User=`** and **`Group=`** Username and group of the user running the service.

4. Enable and start the service:

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now flamenco-worker.service
   ```

5. Verify and inspect logs:

   ```bash
   systemctl status flamenco-worker.service
   ```

   View the full logs:

   ```bash
   journalctl -u flamenco-worker.service
   ```

   Follow live logs:

    ```bash
    journalctl -f -u flamenco-worker.service
    ```

### Flamenco Manager

{{< hint type=info >}}

If have already created the `flamenco` user, use it here.

{{< /hint >}}

1. Copy the **flamenco-manager** binary to your preferred install location:

   ```bash
   sudo mkdir /opt/flamenco
   sudo cp flamenco-manager /opt/flamenco/
   ```

   Set ownership:

   ```bash
   sudo chown -R flamenco:flamenco /opt/flamenco
   ```

2. Create the systemd unit file:

   ```bash
   sudo tee /etc/systemd/system/flamenco-manager.service <<EOT
   [Unit]
   Description=Flamenco Manager
   Documentation=https://flamenco.blender.org/
   After=network.target
   RequiresMountsFor=/mnt/shared

   [Service]
   ExecStart=/opt/flamenco/flamenco-manager
   WorkingDirectory=/opt/flamenco

   User=flamenco
   Group=flamenco

   Restart=on-failure
   RestartSec=1s

   [Install]
   WantedBy=multi-user.target
   EOT
   ```

   Update the following fields as needed:

   - **`RequiresMountsFor=`** Path to your shared storage mount.

   - **`ExecStart=`** Full path to the `flamenco-manager` binary.

   - **`WorkingDirectory=`** Path to directory containing the binary.

   - **`User=`** and **`Group=`** Username and group of the user running the service.

3. Enable and start the service:

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now flamenco-manager.service
   ```

4. Verify and inspect logs:

   ```bash
   systemctl status flamenco-manager.service
   ```

   View the full logs:

   ```bash
   journalctl -u flamenco-manager.service
   ```

   Follow live logs:

    ```bash
    journalctl -f -u flamenco-manager.service
    ```

### Services Hardening

After setting up and using the basic configuration on this guide, you might want to harden your services to make them more robust and secure.

Here are a few properties that you can add under the **`[Service]`** section:

```ini
[Service]
# Ensures that the service and any of its child processes cannot elevate their privileges.
NoNewPrivileges=true

# Creates and isolated `tmp` directory for the service.
PrivateTmp=true

# Makes the OS filesystem read-only for the service.
ProtectSystem=strict

# Restricts access to user home directory for the service.
ProtectHome=true

# Required when using ProtectSystem or ProtectHome to allow write access
ReadWritePaths=/mnt/shared /home/flamenco/.local/share/flamenco
```

Additional properties:

- **`CPUSchedulingPolicy=idle`** and **`Nice=19`**: Recommended for the Worker if you need to use the same computer for other things, it makes the process run at the lowest possible CPU priority.

### Troubleshooting

Most issues are caused by incorrect paths or permissions.

Check logs first:

```bash
sudo journalctl -u flamenco-manager.service
# or
sudo journalctl -u flamenco-worker.service
```

Common issues:

1. **Service Fails with `code=exited`**: The path in `ExecStart=` might be incorrect, or the binary is not executable.

   Test running manually:

   ```bash
   sudo -u flamenco /opt/flamenco/flamenco-manager
   # or
   sudo -u flamenco /mnt/shared/flamenco-worker
   ```

2. **"Permission Denied" errors in the logs**: Ensure the service user can read/write required paths:

   ```bash
   sudo -u flamenco touch /opt/flamenco/test.txt
   sudo -u flamenco touch /mnt/shared/test.txt
   ```
