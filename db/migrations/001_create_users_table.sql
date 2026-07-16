CREATE TABLE users (
    userid serial Primary key,
    username varchar(50) not null unique,
    password varchar(255) not null,
    email varchar(100) not null unique,
    create_date timestamp default current_timestamp 
);
