create unique index idx_users_login on users(login);

create index idx_subscriptions_user_id on subscriptions(user_id);

create index idx_subscriptions_service_name on subscriptions(service_name);

create index idx_subscriptions_user_service on subscriptions(user_id, service_name);