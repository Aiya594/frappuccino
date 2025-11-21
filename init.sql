create type status_types as enum('open', 'closed'); 

--inventory
create table inventory (
    ingr_id varchar primary key, 
    name varchar(255) not null,
    quantity numeric not null ,
    unit varchar(10) not null 
);

create table inventory_transaction(
    id primary key,
    ingr_id varchar not null, 
    quantity_changed numeric ,
    updated_at timestamp not null default current_timestamp,

    foreign key (ingr_id) references inventory (ingr_id)
);

--menu 
create table menu_items(
    item_id varchar primary key,
    name varchar(255) not null ,
    price numeric not null ,
    description text ,
    created_at timestamp not null default current_timestamp
);

create table menu_item_ingredients(
    mii_id primary key ,
    ingr_id varchar not null ,
    item_id varchar not null,
    quantity numeric not null,

    foreign key (ingr_id) references inventory (ingr_id),
    foreign key (item_id) references menu_items (item_id)
);

create table price_history(
    id primary key ,
    item_id varchar not null ,
    old_price numeric not null,
    new_price numeric not null,
    foreign key (item_id) references menu_items (item_id)
);

--orders 
create table orders(
    order_id varchar primary key ,
    status status_types, 
    customer_name varchar(30) not null,
    recieved_at timestamp not null default current_timestamp,
    created_at timestamp not null default current_timestamp,
    total_price numeric not null 
);

create table order_items(
    id primary key ,
    order_id varchar not null, --from orders
    item_id varchar not null,--from menu_items
    quantity integer not null,
    price numeric not null, --quantity*menu_items(price)
    customization jsonb ,
    
    foreign key (order_id) references orders (order_id),
    foreign key (item_id) references menu_items (item_id)
);

create table order_status_history(
    id primary key ,
    order_id varchar not null,
    status status_types,
    updated_at timestamp not null default current_timestamp,
    foreign key (order_id) references orders (order_id)
);

