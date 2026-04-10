---
title: Running as Services
weight: 10
---

Flamenco can be configured to operate in the background through system services. The configuration is different for each operating system, so this page will provide a very basic working example for each, so you can expand it later as you need.

Please refer to the [Quickstart]({{< ref "usage/quickstart" >}}) if you haven't already downloaded and set up Flamenco.

## Linux

Linux has many different init systems, such as systemd, OpenRC, runit and others... For simplicity this guide will only cover **systemd** due to it being the most popular among all linux distros.

**Flamenco Manager**

1. Copy the **flamenco-manager** binary to `/opt/flamenco` or your desired install location:

    ```bash
    sudo mkdir /opt/flamenco 
    sudo cp flamenco-manager /opt/flamenco/
    ``` 

2. Use a dedicated **non-privileged user** to run the service:

    Skip this if you wish to use your own user instead.
    
    ```bash
    sudo useradd flamenco
    ```

    Change ownership of the install location to make sure our non-privileged user has access and is able to execute flamenco-manager.

    If you're using your own user, replace `flamenco` with your `username`.

    ```bash
    sudo chown -R flamenco:flamenco /opt/flamenco
    ```

3. Create the `flamenco-manager.service` systemd unit file at the specified location:

    ```bash
    sudo touch /etc/systemd/system/flamenco-manager.service
    ```
    
4. Open a text editor with elevated privileges and paste the following in the file:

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

    Before saving the file, if you're using a different install location or user. Change the following properties:
    
    - `ExecStart=` Replace this with the full path pointing to flamenco-manager binary.

    - `WorkingDirectory=` Replace it with the path to the directory from which flamenco-manager is being executed. 
    
    - `User=` and `Group=` Replace them with the username and group name of the non-privileged user.

5. Save the file
6. Reload systemd daemon to apply changes:

    ```bash
    sudo systemctl daemon-reload
    ```

7. Run the service and enable it for automatic initialization on boot:

    ```bash
    sudo systemctl enable --now flamenco-manager.service
    ```

8. Checking logs:

    ```bash
    journalctl -u flamenco-manager.service
    ```
    Appending `-f` flag will follow (newest) updates from the log. [See more](https://unix.stackexchange.com/a/225407)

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