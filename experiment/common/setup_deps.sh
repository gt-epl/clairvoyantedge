#!/bin/bash

# Setup dependencies
# This is for the server that runs the cloud and client runner. e.g., node0 on Cloudlab.

sudo apt-get update
sudo apt-get install -y python3-pip yq


echo "Setting up Redis"
sudo apt-get install lsb-release curl gpg python3-pip
curl -fsSL https://packages.redis.io/gpg | sudo gpg --dearmor -o /usr/share/keyrings/redis-archive-keyring.gpg
sudo chmod 644 /usr/share/keyrings/redis-archive-keyring.gpg
echo "deb [signed-by=/usr/share/keyrings/redis-archive-keyring.gpg] https://packages.redis.io/deb $(lsb_release -cs) main" | sudo tee /etc/apt/sources.list.d/redis.list
sudo apt-get update
sudo apt-get install -y redis
pip install redis

echo "Setting up yq"
sudo add-apt-repository ppa:rmescandon/yq -y
sudo apt-get update
sudo apt-get install -y yq