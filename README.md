# Botify
A system that connects multiple devices, using Lua scripts to control them.

# Sprint Goals

We will use the POC we wrote, and make the scripts able to send outgoing communications to the service. We will make the service able to send a request to pair to an account. The service will be a linux service (for now). The service will be able to listen for an action from the server and perform it. (And if we have time it will be able to receive a query as well).


Technologies:
GO, Lua, SQLite, C/C++, Linux kernel, Linux Kernel module library, Gopher-Lua library

Tasks:
Refactor the server POC
Create a service that can run in the background and on startup.
Add the ability to request to pair to the server from service.
Add the ability to accept the pair request from the server.
Add the ability to perform an action on the device (service side)
Add the ability to listen for an action.
Add the ability for the server to send actions.
(Optional) Add the ability to send network requests.

