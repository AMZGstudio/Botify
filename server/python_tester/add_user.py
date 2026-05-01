import sqlite3
import hashlib

def delete_all_users():
    conn = sqlite3.connect('db.sqlite')
    c = conn.cursor()
    c.execute("DELETE FROM user")
    conn.commit()
    conn.close()

def print_all_data():
    conn = sqlite3.connect('db.sqlite')
    c = conn.cursor()
    # find all the tables in the database
    c.execute("SELECT name FROM sqlite_master WHERE type='table';")
    tables = c.fetchall()

    # print all the data in the tables
    for table_name in tables:
        print(table_name[0])
        c.execute("SELECT * FROM " + table_name[0])
        print(c.fetchall())

def add_user(username, password, email, phone):
    conn = sqlite3.connect('db.sqlite')
    c = conn.cursor()
    hash = hashlib.sha256(password.encode('utf-8')).hexdigest()
    c.execute("INSERT INTO user (name, password, email, phone) VALUES (?, ?, ?, ?)", (username, hash, email, phone))
    conn.commit()
    conn.close()

def get_user(username, password):
    # hash 256 the password
    hash = hashlib.sha256(password.encode('utf-8')).hexdigest()
    conn = sqlite3.connect('db.sqlite')
    c = conn.cursor()
    c.execute("SELECT * FROM user WHERE name=? AND password=?", (username, hash))
    user = c.fetchone()
    print(user)

    if user is None:
        # get all the users
        c.execute("SELECT * FROM user")
        users = c.fetchall()
        print(users)

if __name__ == '__main__':
    # remove all the users
    delete_all_users()
    # add a user
    add_user("test", "test", "0", "0")
    # print all the data
    print_all_data()

