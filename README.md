infra-doc
Infrastructure Document Generator written in Go.

Linuxサーバの情報を収集し、設計書やインベントリを自動生成するCLIツールです。

Features
Linux server information scanning
JSON export
JSON import
Infrastructure document generation
Multi-server inventory generation
Collected Information
Hostname
OS
CPU
Memory
Disk
Network Interface
IP Address
Installation
git clone https://github.com/shunya001/infra-doc.git

cd infra-doc

go mod tidy
Usage
Scan Linux Server
Scan the current Linux server and generate documents.

go run . scan -p web-prod
Generated files:

output/
├── server_info.json
├── system_info.md
├── basic_design.md
└── parameter_sheet.md
Import JSON
Generate documents from exported JSON.

go run . import output/server_info.json
Generated files:

output/
├── system_info.md
├── basic_design.md
└── parameter_sheet.md
Generate Server Inventory
Generate inventory from multiple JSON files.

go run . inventory
Generated file:

output/
└── server_inventory.md
Example JSON
{
  "project": "web-prod",
  "hostname": "server01",
  "os": "Ubuntu 24.04",
  "cpu": "Intel Xeon",
  "memory": "8Gi",
  "disk": "50G",
  "network_interface": "eth0",
  "ip_address": "192.168.1.10"
}
Example Inventory
# Server Inventory

| Hostname | OS | CPU | Memory | Disk | IP |
|----------|----|------|--------|------|----|
| web01 | Ubuntu | Xeon | 8Gi | 50G | 10.0.0.1 |
| web02 | Ubuntu | Xeon | 8Gi | 50G | 10.0.0.2 |
Roadmap
Linux Server Scan
JSON Export
JSON Import
Infrastructure Document Generation
Multi Server Inventory
Excel Export
Terraform Integration
AWS Integration
日本語
概要
Linuxサーバの情報を取得し、設計書やインベントリを自動生成するCLIツールです。

機能
Linux情報収集
JSON出力
JSON読込
基本設計書生成
パラメータシート生成
構築手順書生成
サーバインベントリ生成
取得可能情報
ホスト名
OS
CPU
メモリ
ディスク
ネットワークインターフェース
IPアドレス
使用例
サーバ情報取得

go run . scan -p web-prod
JSONから設計書生成

go run . import output/server_info.json
インベントリ生成

go run . inventory
今後の予定
Excel出力
Terraform連携
AWS連携