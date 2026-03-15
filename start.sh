#!/bin/bash

REMOTE_USER="neo"
REMOTE_HOST="192.168.126.131"
REMOTE_TEMP_DIR="/tmp/blockchain-config"
TEST_USERNAME="testuser"
TEST_PASSWORD="testpassword"
TEST_USER_DIR="testuser-msp"
CURRENT_WORK_DIR="$(pwd)/config"

ssh -T "$REMOTE_USER@$REMOTE_HOST" << EOF
    rm -rf $REMOTE_TEMP_DIR || { echo "清理旧临时目录失败"; exit 1; }
    mkdir -p $REMOTE_TEMP_DIR || { echo "创建临时目录失败"; exit 1; }
    cd $REMOTE_TEMP_DIR || { echo "切换目录失败"; exit 1; }
    mkdir -p $TEST_USER_DIR || { echo "创建用户目录失败"; exit 1; }
    export PATH=$HOME/fabric-samples/bin:$PATH || { echo "设置 PATH 失败"; exit 1; }
    export FABRIC_CA_CLIENT_HOME=$REMOTE_TEMP_DIR || { echo "设置 FABRIC_CA_CLIENT_HOME 失败"; exit 1; }
    cp $HOME/fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt $REMOTE_TEMP_DIR || { echo "复制 CA 证书失败"; exit 1; }
    fabric-ca-client enroll --url https://admin:adminpw@localhost:7054  --mspdir admin-msp --tls.certfiles ./ca.crt || { echo "获取管理员MSP失败"; exit 1; }
    fabric-ca-client register --url https://admin:adminpw@localhost:7054 --id.name $TEST_USERNAME --id.secret $TEST_PASSWORD --id.type client --tls.certfiles ./ca.crt || { echo "用户注册失败"; exit 1; }
    fabric-ca-client enroll --url https://$TEST_USERNAME:$TEST_PASSWORD@localhost:7054 --mspdir $TEST_USER_DIR --tls.certfiles ./ca.crt || { echo "获取用户MSP失败"; exit 1; }

EOF

if [ $? -ne 0 ]; then
    echo "SSH 连接或远程命令执行失败。请检查用户名、主机或命令语法。"
    exit 1
fi

scp -r "$REMOTE_USER@$REMOTE_HOST:$REMOTE_TEMP_DIR/$TEST_USER_DIR" $CURRENT_WORK_DIR || { echo "下载用户 MSP 失败"; exit 1; }

scp "$REMOTE_USER@$REMOTE_HOST:$REMOTE_TEMP_DIR/ca.crt" $CURRENT_WORK_DIR || { echo "下载 CA 证书失败"; exit 1; }
