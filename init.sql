create type status_types as enum('open', 'closed'); 
create type unit_measurements as enum('g', 'ml', 'shots'); 

--inventory
create table inventory (
    ingr_id varchar primary key, 
    name varchar(255) not null unique,
    quantity numeric not null check(quantity>=0),
    unit varchar(10) not null 
);

create table inventory_transaction(
    id varchar primary key,
    ingr_id varchar not null, 
    quantity_changed numeric ,
    updated_at timestamp not null default current_timestamp,

    foreign key (ingr_id) references inventory (ingr_id)
);

--menu 
create table menu_items(
    item_id varchar primary key,
    name varchar(255) not null unique,
    price numeric not null check(price>0),
    description text,
    created_at timestamp not null default current_timestamp
);

create table menu_item_ingredients(
    mii_id varchar primary key , --or primary key(ingr_id, item_id)
    ingr_id varchar not null ,
    item_id varchar not null,
    quantity numeric not null check(quantity>0),

    foreign key (ingr_id) references inventory (ingr_id),
    foreign key (item_id) references menu_items (item_id)
);

create table price_history(
    id varchar primary key , 
    item_id varchar not null ,
    old_price numeric not null check(price>0),
    new_price numeric not null(price>0),
    foreign key (item_id) references menu_items (item_id)
);

--orders 
create table orders(
    order_id varchar primary key ,
    status status_types not null default 'open', 
    customer_name varchar(30) not null,
    received_at timestamp not null default current_timestamp,
    created_at timestamp not null default current_timestamp,
    total_price numeric not null check(total_price>0) 
);

create table order_items(
    id varchar primary key , --or primary key(order_id, item_id)
    order_id varchar not null, --from orders
    item_id varchar not null,--from menu_items
    quantity integer not null check(quantity>0),
    price numeric not null check(price>0), --quantity*menu_items(price)
    customization jsonb ,
    
    foreign key (order_id) references orders (order_id),
    foreign key (item_id) references menu_items (item_id)
);

create table order_status_history(
    id varchar primary key , 
    order_id varchar not null,
    status status_types,
    updated_at timestamp not null default current_timestamp,
    foreign key (order_id) references orders (order_id)
);


--indexes for performance optimization

--speeds up the searching of all transactions of concrete ingr
create index idx_inventory_transaction_ingr on inventory_transaction(ingr_id)

--speeds up the searching of the history of concrete order
create index idx_order_status_history_order on order_status_history(order_id);

