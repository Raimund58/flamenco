---
title: Running as Background Service
weight: 10
---

Flamenco can be configured to operate in the background through system services. The configuration is different for each operating system, so this page will provide a very basic working example for each, so you can expand it later as you need.

> **macOS and Windows:** Service configuration guides are going to be added later.

Please refer to the [Quickstart]({{< ref "usage/quickstart" >}}) if you haven't already downloaded and set up Flamenco.

## Linux

Linux has many different init systems, such as systemd, OpenRC, runit and others... For simplicity this guide will only cover **systemd** due to it being the most popular among all linux distros.

### Flamenco Manager

1. Copy the **flamenco-manager** binary to `/opt/flamenco` or your preferred install location:

   ```bash
   sudo mkdir /opt/flamenco
   sudo cp flamenco-manager /opt/flamenco/
   ```

2. Create a dedicated **non-privileged user** to run the service:

   **Note**: Skip this part of the step if you want to use your own user instead.

   ```bash
   sudo useradd --system --user-group --no-create-home flamenco
   ```

   If this computer will **also run the Worker** service, use `--create-home` instead:

   ```bash
   sudo useradd --system --user-group --create-home flamenco
   ```

   Transfer ownership of the install directory to that user:

   **Note**: If you're using your own user, replace `flamenco:flamenco` with your `username:groupname`

   ```bash
   sudo chown -R flamenco:flamenco /opt/flamenco
   ```

3. Create the systemd unit file:

   ```bash
   sudo systemctl edit --full --force --stdin flamenco-manager <<EOF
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
   EOF
   ```

   Then open the file to edit it with your preferred text editor:

   **Note:** Replace `text-editor` with any text editor that the root user can use, for example: `vim`. Otherwise `nano` is used by default.

   ```bash
   sudo EDITOR=text-editor systemctl edit --full flamenco-manager.service
   ```

   - **`RequiresMountsFor=`** this **must be replaced** with the actual mount point of your shared storage path. This location has to be accessible by the user or group with read and write permissions.

   - **`ExecStart=`** replace with the full path to the `flamenco-manager` binary.

   - **`WorkingDirectory=`** replace with the path containing the binary.

   - **`User=`** and **`Group=`** replace them with username and group of the user running the service.

4. Start the service and enable it to run automatically on boot:

   ```bash
   sudo systemctl enable --now flamenco-manager.service
   ```

5. Verify the service is running and inspect its logs:

   ```bash
   systemctl status flamenco-manager.service
   ```

   View the full logs:

   ```bash
   journalctl -u flamenco-manager.service
   ```

   > **Tip:** Add `-f` to follow the log output live:
   >
   > ```bash
   > journalctl -f -u flamenco-manager.service
   > ```

### Flamenco Worker

1. Copy the **flamenco-worker** binary to your shared storage or another location such as `/opt/flamenco/`:

   **Note:** Keeping the worker binary on a shared storage simplifies [Upgrading]({{< ref "usage/upgrading" >}}), since you only need to replace the executable in one place.

   ```bash
   cp flamenco-worker /mnt/shared
   ```

2. Create a dedicated **non-privileged user** to run the service:

   **Note:** Skip this if you have already created the `flamenco` user, or prefer to use your own.

   ```bash
   sudo useradd --system --user-group --create-home flamenco
   ```

   Then create the flamenco local data directory:

   **Note**: If you're using your own user, replace `flamenco` with your `username`. The rest of the path after the `.local/` flag stays the same.

   ```bash
   sudo -u flamenco mkdir -p /home/flamenco/.local/share/flamenco
   ```

3. Create the systemd unit file:

   ```bash
   sudo systemctl edit --full --force --stdin flamenco-worker <<EOF
   [Unit]
   Description=Flamenco Worker
   RequiresMountsFor=/mnt/shared

   [Service]
   ExecStart=/mnt/shared/flamenco-worker -manager http://127.0.0.1:8080 -restart-exit-code 47
   WorkingDirectory=/home/flamenco/.local/share/flamenco

   User=flamenco
   Group=flamenco

   RestartPreventExitStatus=SIGUSR1 SIGUSR2
   RestartForceExitStatus=47
   Restart=on-failure
   RestartSec=1s

   [Install]
   WantedBy=multi-user.target
   EOF
   ```

   Then open the file to edit it with your preferred text editor:

   **Note:** Replace `text-editor` with any text editor that the root user can use, for example: `vim`. Otherwise `nano` is used by default.

   ```bash
   sudo EDITOR=text-editor systemctl edit --full flamenco-worker.service
   ```

   - **`RequiresMountsFor=`** this **must be replaced** with the actual mount point of your shared storage path. This location has to be accessible by the user or group with read and write permissions.

   - **`ExecStart=`** replace with the full path to the `flamenco-worker` binary. The `-manager` flag is optional but recommended for sign-on predictability, replace `http://127.0.0.1:8080` with the actual address of your Flamenco Manager.

   - **`WorkingDirectory=`** replace `/home/flamenco/` with the `/home/username/` running the service.

   - **`User=`** and **`Group=`** replace them with username and group of the user running the service.

4. Start the service and enable it to run automatically on boot:

   ```bash
   sudo systemctl enable --now flamenco-worker.service
   ```

5. Verify the service is running and inspect its logs:

   ```bash
   systemctl status flamenco-worker.service
   ```

   View the full logs:

   ```bash
   journalctl -u flamenco-worker.service
   ```

   > **Tip:** Add `-f` to follow the log output live:
   >
   > ```bash
   > journalctl -f -u flamenco-worker.service
   > ```

### Services Hardening

After setting up and using the basic configuration on this guide, you might want to harden your services to make them more robust and secure.

Here are a few properties that you can add to them under the **`[Service]`** section.

- **`CPUSchedulingPolicy=idle`** and **`Nice=19`** this is recommended for the Worker if you need to use the same computer for other things, it makes the process run at the lowest possible CPU priority.

- **`NoNewPrivileges=true`** this ensures that the service and any of its child processes cannot elevate their privileges.

- **`ProtectSystem=strict`** this makes the OS filesystem read-only for the service.

- **`ProtectHome=true`** this restricts access to user home directory for the service.

- **`ReadWritePaths=`** this whitelists directories that the service can write to, if using `ProtectSystem` and/or `ProtectHome` make sure to include the paths that the service needs here.

- **`PrivateTmp=true`** this creates and isolated `tmp` directory for the service.

### Troubleshooting

Most issues you might face are going to be from file permissions or incorrect paths. If a service fails to start or behave correctly, your first step should always be to check the systemd logs:

```bash
sudo journalctl -u flamenco-manager.service
# or
sudo journalctl -u flamenco-worker.service
```

Here are common issues and how to resolve them (use your own paths):

1. **Service Fails with `code=exited`**: This error means systemd could not execute the Flamenco binary. The path in `ExecStart=` might be incorrect, or something else is preventing its execution. Verify the exact path in your unit file and try running it from terminal:

   ```bash
   sudo -u flamenco /opt/flamenco/flamenco-manager
   # or
   sudo -u flamenco /mnt/shared/flamenco-worker
   ```

2. **"Permission Denied" errors in the logs**: The user running the service does not have ownership or read/write permissions to the `WorkingDirectory` or the shared storage `(/mnt/shared)`. Try to create a file to test it out:

   ```bash
   sudo -u flamenco touch /opt/flamenco/test.txt
   # or
   sudo -u flamenco touch /mnt/shared/test.txt
   ```

3. **Worker doesn't find the Manager**: Check the `-manager http://127.0.0.1:8080` flag in `flamenco-worker.service` it must contain the actual IP address and port where your Flamenco Manager is running. You can try to remove it entirely to allow the Worker use its autodiscovery feature:

   ```ini
   ExecStart=/mnt/shared/flamenco-worker -restart-exit-code 47
   ```
