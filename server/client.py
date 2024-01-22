import socket
import json
import enum
import struct

class Command(enum.Enum):
    LOGIN = enum.auto()
    SIGNUP = enum.auto()
    AUTHENTICATE = enum.auto()
    UPLOAD_SCRIPT = enum.auto()
    GET_SCRIPT = enum.auto()
    GET_SCRIPT_LIST = enum.auto()
    EDIT_SCRIPT = enum.auto()
    REMOVE_SCRIPT = enum.auto()
    ACTIVATE_SCRIPT = enum.auto()
    DISABLE_SCRIPT = enum.auto()
    GET_SERVICES = enum.auto()
    TRIGGER = enum.auto()
    ACTION = enum.auto()


def serialize_message(code, dict):
    # Create a new dict with the header and the original dict
    data = {"code": code, "data": dict}

    msg = json.dumps(data)
    len_in_bytes = int.to_bytes(len(msg), length=4, byteorder="little")
    data_in_bytes = msg.encode()

    msg_serialized = len_in_bytes + data_in_bytes
    return msg_serialized


def deserialize_message(msg):
    msg_len = int.from_bytes(msg[1:4], byteorder='little')
    data = msg[4:].decode()

    message_dict = json.loads(data)

    return message_dict['code'], message_dict['data']

def get_script_code():
    script = ""

    print("write your script, when you finish write two empty lines")

    while True:
        line = input()
        if line == "":
            break
        script += line + "\n"

    return script

def main():
    # create a socket
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    # connect to the server
    s.connect(("127.0.0.1", 8080))

    # create a menu
    while True:
        choice = input("1 - login\n2 - signup\n3 - upload script\n4 - remove script\n5 - edit script\nelse - exit\n")
        if choice == "1":
            # we want to login
            username = input("username: ")
            password = input("password: ")
            request = serialize_message(Command.LOGIN.value-1, {"username": username, "password": password})
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            # decentralize the response
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "2":
            # we want to signup
            username = input("username: ")
            password = input("password: ")
            request = serialize_message(Command.SIGNUP.value-1, {"username": username, "password": password})
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            # decentralize the response
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "3":
            # we want to upload a script
            script_name = input("script name: ")
            script = get_script_code()
            request = serialize_message(Command.UPLOAD_SCRIPT.value-1, {"scriptName": script_name, "script": script})
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            # decentralize the response
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "4":
            # we want to get a script
            script_name = input("script name: ")
            request = serialize_message(Command.REMOVE_SCRIPT.value-1, {"scriptName": script_name})
            
            # send the request
            print(request)
            s.send(request)
            # get the response
            response = s.recv(1024)
            header, dict = deserialize_message(response)
            # print the response
            print(dict)

        elif choice == "5":
            script_name = input("script name: ")
            script = get_script_code()
            
            request = serialize_message(Command.UPLOAD_SCRIPT.value-1, {"scriptName": script_name, "script": script})

            print(request)
            s.send(request)

            response = s.recv(1024)
            header, dict = deserialize_message(response)
            print(dict)

        else:
            # we want to exit
            break

if __name__ == '__main__':
    main()