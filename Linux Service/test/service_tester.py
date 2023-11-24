import socket
import json


def serialize_msg(msg: str):
    len_in_bytes = int.to_bytes(len(msg), length=4, byteorder="big")
    data_in_bytes = msg.encode()

    msg_serialized = len_in_bytes + data_in_bytes
    return msg_serialized


def deserialize_msg(msg):
    msg_len = int.from_bytes(msg[1:4], byteorder='big')
    data = msg[4:].decode()

    return data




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

        while True:
            # receive a packet
            request = client_socket.recv(1024)
            data = deserialize_msg(request)
            print("Received packet:", data)
            data = json.loads(data)
            
            print("code:", data['code'])
            if (int(data['code']) == 3): # code for registering service
                print("username:", data['data']['user'])
                print("password:", data['data']['pass'])
                print("service_name:", data['data']['service_name'])

                response = {'code': 3, "data": {"communication_id": "1234"}}
                encoded = serialize_msg(json.dumps(response))
                client_socket.send(encoded)
            
            if (int(data['code']) == 4): # code for registering service
                print("communication_id:", data['data']['communication_id'])

                print("From now on, now that we have a connection, and we know who it is, we can send it things.")

                    
        # Close the client socket
        client_socket.close()



if __name__ == '__main__':
    main()