import socket

def main():
    # Create a socket object
    server_socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)

    # Bind the socket to a specific port
    server_socket.bind(('127.0.0.1', 9090))  # Use '0.0.0.0' to listen on all available interfaces

    # Listen for incoming connections
    server_socket.listen(5)  # Number of connections the server can have in the queue

    print("Server is listening on port 9090")

    while True:
        # Accept incoming connections
        client_socket, client_address = server_socket.accept()

        print(f"Connection from {client_address} has been established!")

        # Do something with the client_socket if needed
        # For instance, you can receive/send data

        # Close the client socket
        client_socket.close()



if __name__ == '__main__':
    main()