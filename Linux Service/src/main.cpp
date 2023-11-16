#include <iostream>
#include "server.hpp"

int main() 
{
    std::cout << "Welcome to the Linux Botify Service!" << std::endl;
    

    // establish connection to the server
    // main thread will listen for commands and dispatch them to the sender.

    // create the portal to communicate to the server with.
    Server server("127.0.0.1", 9090);
    server.start_server_thread();

    while (true) 
    {
        std::string command;
        std::cin >> command;

        if (command == "exit") {
            exit(0);
        }
    }
}