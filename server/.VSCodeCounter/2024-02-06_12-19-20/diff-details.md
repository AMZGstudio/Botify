# Diff Details

Date : 2024-02-06 12:19:20

Directory c:\\dev\\Botify\\server

Total : 47 files,  874 codes, 74 comments, 117 blanks, all 1065 lines

[Summary](results.md) / [Details](details.md) / [Diff Summary](diff.md) / Diff Details

## Files
| filename | language | code | comment | blank | total |
| :--- | :--- | ---: | ---: | ---: | ---: |
| [account/account.go](/account/account.go) | Go | 70 | 2 | 22 | 94 |
| [account/user.go](/account/user.go) | Go | 84 | 13 | 25 | 122 |
| [add_user.py](/add_user.py) | Python | 39 | 7 | 9 | 55 |
| [client.py](/client.py) | Python | 91 | 24 | 25 | 140 |
| [db/database.go](/db/database.go) | Go | 599 | 34 | 173 | 806 |
| [go.mod](/go.mod) | Go Module File | 6 | 0 | 3 | 9 |
| [go.sum](/go.sum) | Go Checksum File | 6 | 0 | 1 | 7 |
| [logger/logger.go](/logger/logger.go) | Go | 74 | 7 | 18 | 99 |
| [main.go](/main.go) | Go | 18 | 9 | 8 | 35 |
| [networking/networking.go](/networking/networking.go) | Go | 29 | 3 | 7 | 39 |
| [objects/script.go](/objects/script.go) | Go | 12 | 3 | 5 | 20 |
| [objects/service.go](/objects/service.go) | Go | 59 | 0 | 20 | 79 |
| [objects/user.go](/objects/user.go) | Go | 12 | 0 | 4 | 16 |
| [packer/package.go](/packer/package.go) | Go | 29 | 4 | 11 | 44 |
| [packer/serialization.go](/packer/serialization.go) | Go | 60 | 10 | 18 | 88 |
| [scripts_manager/script_externals_funcs.go](/scripts_manager/script_externals_funcs.go) | Go | 92 | 37 | 33 | 162 |
| [scripts_manager/scripts_manager.go](/scripts_manager/scripts_manager.go) | Go | 116 | 53 | 34 | 203 |
| [server_control/server_control.go](/server_control/server_control.go) | Go | 112 | 0 | 23 | 135 |
| [service_connection_manager/service_connection_manager.go](/service_connection_manager/service_connection_manager.go) | Go | 336 | 57 | 90 | 483 |
| [user_connection_manager/user_connection_manager.go](/user_connection_manager/user_connection_manager.go) | Go | 307 | 72 | 103 | 482 |
| [userdata/1/logs/2.log](/userdata/1/logs/2.log) | Log | 566 | 0 | 1 | 567 |
| [userdata/1/logs/3.log](/userdata/1/logs/3.log) | Log | 566 | 0 | 1 | 567 |
| [userdata/1/logs/4.log](/userdata/1/logs/4.log) | Log | 210 | 0 | 1 | 211 |
| [userdata/1/scripts/2.lua](/userdata/1/scripts/2.lua) | Lua | 1 | 0 | 0 | 1 |
| [userdata/1/scripts/3.lua](/userdata/1/scripts/3.lua) | Lua | 1 | 0 | 0 | 1 |
| [userdata/1/scripts/4.lua](/userdata/1/scripts/4.lua) | Lua | 1 | 0 | 0 | 1 |
| [c:\dev\uriel-matan-205\server\account\account.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Caccount%5Caccount.go) | Go | -61 | -2 | -18 | -81 |
| [c:\dev\uriel-matan-205\server\account\user.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Caccount%5Cuser.go) | Go | -111 | -17 | -29 | -157 |
| [c:\dev\uriel-matan-205\server\client.py](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cclient.py) | Python | -92 | -36 | -19 | -147 |
| [c:\dev\uriel-matan-205\server\db\database.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cdb%5Cdatabase.go) | Go | -478 | -28 | -145 | -651 |
| [c:\dev\uriel-matan-205\server\db\service.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cdb%5Cservice.go) | Go | -32 | 0 | -11 | -43 |
| [c:\dev\uriel-matan-205\server\go.mod](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cgo.mod) | Go Module File | -6 | 0 | -3 | -9 |
| [c:\dev\uriel-matan-205\server\go.sum](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cgo.sum) | Go Checksum File | -6 | 0 | -1 | -7 |
| [c:\dev\uriel-matan-205\server\logger\logger.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Clogger%5Clogger.go) | Go | -67 | -7 | -17 | -91 |
| [c:\dev\uriel-matan-205\server\main.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cmain.go) | Go | -18 | -9 | -8 | -35 |
| [c:\dev\uriel-matan-205\server\networking\networking.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cnetworking%5Cnetworking.go) | Go | -26 | -3 | -6 | -35 |
| [c:\dev\uriel-matan-205\server\packer\package.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cpacker%5Cpackage.go) | Go | -19 | 0 | -5 | -24 |
| [c:\dev\uriel-matan-205\server\packer\serialization.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cpacker%5Cserialization.go) | Go | -60 | -10 | -18 | -88 |
| [c:\dev\uriel-matan-205\server\script\script.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cscript%5Cscript.go) | Go | -38 | -4 | -11 | -53 |
| [c:\dev\uriel-matan-205\server\scripts_manager\script_externals_funcs.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cscripts_manager%5Cscript_externals_funcs.go) | Go | -82 | -30 | -31 | -143 |
| [c:\dev\uriel-matan-205\server\scripts_manager\scripts_manager.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cscripts_manager%5Cscripts_manager.go) | Go | -136 | -21 | -31 | -188 |
| [c:\dev\uriel-matan-205\server\server_control\server_control.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cserver_control%5Cserver_control.go) | Go | -109 | 0 | -23 | -132 |
| [c:\dev\uriel-matan-205\server\service_connection_manager\service_connection_manager.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cservice_connection_manager%5Cservice_connection_manager.go) | Go | -283 | -40 | -78 | -401 |
| [c:\dev\uriel-matan-205\server\user_connection_manager\user_connection_manager.go](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cuser_connection_manager%5Cuser_connection_manager.go) | Go | -182 | -54 | -61 | -297 |
| [c:\dev\uriel-matan-205\server\userdata\amzg\logs\code.log](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cuserdata%5Camzg%5Clogs%5Ccode.log) | Log | -812 | 0 | -1 | -813 |
| [c:\dev\uriel-matan-205\server\userdata\amzg\scripts\code.lua](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cuserdata%5Camzg%5Cscripts%5Ccode.lua) | Lua | -2 | 0 | -1 | -3 |
| [c:\dev\uriel-matan-205\server\userdata\amzg\scripts\query_test.lua](/c:%5Cdev%5Curiel-matan-205%5Cserver%5Cuserdata%5Camzg%5Cscripts%5Cquery_test.lua) | Lua | -2 | 0 | -1 | -3 |

[Summary](results.md) / [Details](details.md) / [Diff Summary](diff.md) / Diff Details