create table subscriptions(
    id uuid primary key,
    service_name varchar(50) not null,
    price int not null,
    start_date date not null,
    end_date date,
    user_id uuid references users (id) not null
);