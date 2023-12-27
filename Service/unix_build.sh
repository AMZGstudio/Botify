#!/bin/bash

# Build your project
make -f makeFile.unix

# Start the application in the background
./build/output &

# Create a systemd service file
echo "[Unit]
Description=My Application

[Service]
ExecStart=$(pwd)/build/output

[Install]
WantedBy=multi-user.target" | sudo tee /etc/systemd/system/myapp.service

# Set the correct permissions for the service file
sudo chmod 644 /etc/systemd/system/myapp.service

# Enable the service so that it starts on boot
sudo systemctl enable myapp.service

# Start the service immediately (without rebooting)
sudo systemctl start myapp.service