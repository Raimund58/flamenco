---
title: Running as Services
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

    Skip this part of the step if you want to use your own user instead.

    ```bash
    sudo useradd flamenco
    ```

    Transfer ownership of the install directory to that user:

    If you're using your own user, replace `flamenco:flamenco` with your `username:username`

    ```bash
    sudo chown -R flamenco:flamenco /opt/flamenco
    ```

3. Create the systemd unit file:

    ```bash
    sudo touch /etc/systemd/system/flamenco-manager.service
    ```

4. Open it in a text editor with elevated privileges and paste the following:

    ```ini
    [Unit]
    Description=Flamenco Manager
    Documentation=https://flamenco.blender.org/
    After=network.target

    [Service]
    ExecStart=/opt/flamenco/flamenco-manager 
    WorkingDirectory=/opt/flamenco

    User=flamenco
    Group=flamenco

    Restart=on-failure
    RestartSec=1s

    [Install]
    WantedBy=multi-user.target
    ```

    If you used a different install location or username, update these fields:

    - **`ExecStart=`** replace with the full path to the `flamenco-manager` binary.

    - **`WorkingDirectory=`** replace with the path containing the binary.

    - **`User=`** and **`Group=`** replace them with username and group of the user running the service.

5. Save the file and reload systemd to apply the changes:

    ```bash
    sudo systemctl daemon-reload
    ```

6. Start the service and enable it to run automatically on boot:

    ```bash
    sudo systemctl enable --now flamenco-manager.service
    ```

7. Verify the service is running and inspect its logs:

    ```bash
    systemctl status flamenco-manager.service
 
    journalctl -u flamenco-manager.service
    ```

    Add `-f` to `journalctl` to follow live log output:

    ```bash
    journalctl -f -u flamenco-manager.service
    ```

---

### Flamenco Worker

1. Copy the **flamenco-worker** binary to your shared drive or another location such as `/opt/flamenco/`:

    Keeping the worker binary on a shared drive simplifies [Upgrading]({{< ref "usage/upgrading" >}}), since you only need to replace the executable in one place.

    ```bash
    cp flamenco-worker /shareddrive
    ```

2. Create a dedicated **non-privileged user** to run the service:

    Skip this step if you want to use your own user instead.

    ```bash
    sudo useradd flamenco
    ```

3. Create the systemd unit file:

    ```bash
    sudo touch /etc/systemd/system/flamenco-worker.service
    ```

4. Open it in a text editor with elevated privileges and paste the following:

    ```ini
    [Unit]
    Description=Flamenco Worker
    After=shareddrive.mount

    [Service]
    ExecStart=/shareddrive/flamenco-worker -manager http://10.11.12.13/ -restart-exit-code 47
    WorkingDirectory=/home/flamenco/.local/share/flamenco

    User=flamenco
    Group=flamenco

    RestartPreventExitStatus=SIGUSR1 SIGUSR2
    RestartForceExitStatus=47
    Restart=on-failure
    RestartSec=1s

    [Install]
    WantedBy=multi-user.target
    ```

    Update these properties as needed:

    - **`After=`** replace `shareddrive` with the actual name of your shared drive storage.

    - **`ExecStart=`** replace with the full path to the `flamenco-worker` binary, and `http://10.11.12.13` with the actual address of your Flamenco Manager.

    - **`WorkingDirectory=`** replace `/home/flamenco/` with the `/home/username/` running the service.

    - **`User=`** and **`Group=`** replace them with username and group of the user running the service.

5. Save the file and reload systemd to apply the changes:

    ```bash
    sudo systemctl daemon-reload
    ```

6. Start the service and enable it to run automatically on boot:

    ```bash
    sudo systemctl enable --now flamenco-worker.service
    ```

7. Verify the service is running and inspect its logs:

    ```bash
    systemctl status flamenco-worker.service
 
    journalctl -u flamenco-worker.service
    ```

    Add `-f` to follow live output:

    ```bash
    journalctl -f -u flamenco-worker.service
    ```
