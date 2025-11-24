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
    ingr_id varchar not null  , 
    quantity_changed numeric ,
    updated_at timestamp not null default current_timestamp,

    foreign key (ingr_id) references inventory (ingr_id) on delete cascade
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
    primary key(ingr_id, item_id), --or mii_id varchar primary key ,
    ingr_id varchar not null ,
    item_id varchar not null,
    quantity numeric not null check(quantity>0),

    foreign key (ingr_id) references inventory (ingr_id) on delete cascade,
    foreign key (item_id) references menu_items (item_id) on delete cascade
);

create table price_history(
    id varchar primary key , 
    item_id varchar not null ,
    old_price numeric not null check(old_price>0),
    new_price numeric not null check(new_price>0),
    foreign key (item_id) references menu_items (item_id) on delete cascade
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
    
    foreign key (order_id) references orders (order_id) on delete cascade,
    foreign key (item_id) references menu_items (item_id) on delete set null
);

create table order_status_history(
    id varchar primary key , 
    order_id varchar not null,
    status status_types,
    updated_at timestamp not null default current_timestamp,
    foreign key (order_id) references orders (order_id) on delete cascade
);


--indexes for performance optimization

--speeds up the searching of all transactions of concrete ingr
create index idx_inventory_transaction_ingr on inventory_transaction(ingr_id);

--speeds up the searching of the history of concrete order
create index idx_order_status_history_order on order_status_history(order_id);



-- INVENTORY (20 items)
insert into inventory(ingr_id, name, quantity, unit) values
('ing01','Espresso Beans', 5000,'g'),
('ing02','Milk', 12000,'ml'),
('ing03','Sugar', 3000,'g'),
('ing04','Chocolate Syrup', 2000,'ml'),
('ing05','Vanilla Syrup', 1500,'ml'),
('ing06','Caramel Syrup', 1700,'ml'),
('ing07','Whipped Cream', 500,'ml'),
('ing08','Tea Leaves', 2500,'g'),
('ing09','Lemon', 200,'g'),
('ing10','Strawberry Syrup', 1800,'ml'),
('ing11','Ice', 9000,'g'),
('ing12','Cinnamon Powder', 300,'g'),
('ing13','Matcha Powder', 400,'g'),
('ing14','Water', 50000,'ml'),
('ing15','Orange Juice', 5000,'ml'),
('ing16','Mint Leaves', 300,'g'),
('ing17','Brown Sugar', 1200,'g'),
('ing18','Cream', 2500,'ml'),
('ing19','Butter', 500,'g'),
('ing20','Honey', 800,'g');

-- INVENTORY TRANSACTIONS
insert into inventory_transaction(id, ingr_id, quantity_changed, updated_at) values
('t001','ing01', -200, now() - interval '20 days'),
('t002','ing02', -500, now() - interval '19 days'),
('t003','ing03', -100, now() - interval '18 days'),
('t004','ing10', -300, now() - interval '15 days'),
('t005','ing05', -150, now() - interval '14 days'),
('t006','ing11', -900, now() - interval '10 days'),
('t007','ing01', 1000, now() - interval '7 days'),
('t008','ing02', 2000, now() - interval '5 days'),
('t009','ing08', -400, now() - interval '3 days'),
('t010','ing14', -2000, now() - interval '1 days');

-- MENU ITEMS (10 items)
insert into menu_items(item_id, name, price, description) values
('m01','Espresso', 800,'Strong black coffee'),
('m02','Latte', 1300,'Milky coffee drink'),
('m03','Cappuccino', 1400,'Foamy coffee'),
('m04','Mocha', 1600,'Chocolate coffee'),
('m05','Americano', 900,'Long black'),
('m06','Matcha Latte', 1700,'Green tea latte'),
('m07','Iced Lemon Tea', 1100,'Refreshing tea with lemon'),
('m08','Caramel Macchiato', 1800,'Caramel flavored coffee'),
('m09','Strawberry Milkshake', 1900,'Sweet strawberry drink'),
('m10','Orange Fresh', 1500,'Fresh squeezed orange juice');


-- MENU INGREDIENT MAPPING
insert into menu_item_ingredients(mii_id, ingr_id, item_id, quantity) values
('mi01','ing01','m01',18),
('mi02','ing01','m02',18),
('mi03','ing02','m02',250),
('mi04','ing01','m03',18),
('mi05','ing02','m03',200),
('mi06','ing04','m04',50),
('mi07','ing01','m04',18),
('mi08','ing14','m05',300),
('mi09','ing01','m05',18),
('mi10','ing13','m06',10),
('mi11','ing02','m06',250),
('mi12','ing08','m07',8),
('mi13','ing09','m07',15),
('mi14','ing06','m08',30),
('mi15','ing01','m08',18),
('mi16','ing10','m09',40),
('mi17','ing02','m09',200),
('mi18','ing15','m10',300);

-- PRICE HISTORY (several months)
insert into price_history(id, item_id, old_price, new_price) values
('ph01','m02',1200,1300),
('ph02','m04',1500,1600),
('ph03','m08',1700,1800),
('ph04','m06',1600,1700),
('ph05','m09',1800,1900);


-- ORDERS (30+ orders)
insert into orders(order_id, status, customer_name, total_price, received_at, created_at) values
('o01','open','Aruzhan',1600, now()-interval '10 days', now()-interval '10 days'),
('o02','closed','Dias',2600, now()-interval '9 days', now()-interval '9 days'),
('o03','open','Mira',800, now()-interval '9 days', now()-interval '9 days'),
('o04','closed','Asem',1700, now()-interval '8 days', now()-interval '8 days'),
('o05','open','Dana',900, now()-interval '7 days', now()-interval '7 days'),
('o06','closed','Nurs',1900, now()-interval '7 days', now()-interval '7 days'),
('o07','closed','Alina',1400, now()-interval '6 days', now()-interval '6 days'),
('o08','open','Samat',1800, now()-interval '6 days', now()-interval '6 days'),
('o09','closed','Dias',1300, now()-interval '5 days', now()-interval '5 days'),
('o10','closed','Aruzhan',1500, now()-interval '5 days', now()-interval '5 days'),
('o11','open','Madi',900, now()-interval '4 days', now()-interval '4 days'),
('o12','closed','Sanya',1100, now()-interval '4 days', now()-interval '4 days'),
('o13','open','Aruzhan',1700, now()-interval '3 days', now()-interval '3 days'),
('o14','closed','Dias',1600, now()-interval '3 days', now()-interval '3 days'),
('o15','open','Laura',2600, now()-interval '3 days', now()-interval '3 days'),
('o16','closed','Maks',900, now()-interval '2 days', now()-interval '2 days'),
('o17','open','Mira',1100, now()-interval '2 days', now()-interval '2 days'),
('o18','closed','Dana',1400, now()-interval '2 days', now()-interval '2 days'),
('o19','open','Alina',800, now()-interval '1 days', now()-interval '1 days'),
('o20','closed','Nurs',1900, now()-interval '1 days', now()-interval '1 days'),
('o21','open','Samat',1500, now()-interval '12 days', now()-interval '12 days'),
('o22','closed','Laura',900, now()-interval '11 days', now()-interval '11 days'),
('o23','open','Madi',2600, now()-interval '10 days', now()-interval '10 days'),
('o24','closed','Mira',1700, now()-interval '9 days', now()-interval '9 days'),
('o25','open','Dana',800, now()-interval '8 days', now()-interval '8 days'),
('o26','closed','Maks',1300, now()-interval '7 days', now()-interval '7 days'),
('o27','open','Asem',1600, now()-interval '6 days', now()-interval '6 days'),
('o28','closed','Aruzhan',1800, now()-interval '5 days', now()-interval '5 days'),
('o29','open','Sanya',1400, now()-interval '4 days', now()-interval '4 days'),
('o30','closed','Dias',1500, now()-interval '3 days', now()-interval '3 days');

-- ORDER ITEMS (for 30 orders)
insert into order_items(id, order_id, item_id, quantity, price, customization) values
('oi01','o01','m04',1,1600,'{}'),
('oi02','o02','m02',2,2600,'{}'),
('oi03','o03','m01',1,800,'{}'),
('oi04','o04','m06',1,1700,'{}'),
('oi05','o05','m05',1,900,'{}'),
('oi06','o06','m09',1,1900,'{}'),
('oi07','o07','m03',1,1400,'{}'),
('oi08','o08','m08',1,1800,'{}'),
('oi09','o09','m02',1,1300,'{}'),
('oi10','o10','m10',1,1500,'{}'),
('oi11','o11','m05',1,900,'{}'),
('oi12','o12','m07',1,1100,'{}'),
('oi13','o13','m06',1,1700,'{}'),
('oi14','o14','m04',1,1600,'{}'),
('oi15','o15','m02',2,2600,'{}'),
('oi16','o16','m01',1,900,'{}'),
('oi17','o17','m07',1,1100,'{}'),
('oi18','o18','m03',1,1400,'{}'),
('oi19','o19','m01',1,800,'{}'),
('oi20','o20','m09',1,1900,'{}'),
('oi21','o21','m10',1,1500,'{}'),
('oi22','o22','m05',1,900,'{}'),
('oi23','o23','m02',2,2600,'{}'),
('oi24','o24','m06',1,1700,'{}'),
('oi25','o25','m01',1,800,'{}'),
('oi26','o26','m03',1,1300,'{}'),
('oi27','o27','m04',1,1600,'{}'),
('oi28','o28','m08',1,1800,'{}'),
('oi29','o29','m07',1,1400,'{}'),
('oi30','o30','m01',1,1500,'{}');

-- ORDER STATUS HISTORY
insert into order_status_history(id, order_id, status, updated_at) values
('h01','o01','open', now()-interval '10 days'),
('h02','o01','closed', now()-interval '9 days'),
('h03','o02','open', now()-interval '9 days'),
('h04','o02','closed', now()-interval '9 days'),
('h05','o03','open', now()-interval '9 days'),
('h06','o04','open', now()-interval '8 days'),
('h07','o04','closed', now()-interval '8 days'),
('h08','o06','open', now()-interval '7 days'),
('h09','o06','closed', now()-interval '7 days'),
('h10','o07','open', now()-interval '6 days'),
('h11','o07','closed', now()-interval '6 days'),
('h12','o09','open', now()-interval '5 days'),
('h13','o09','closed', now()-interval '5 days'),
('h14','o10','open', now()-interval '5 days'),
('h15','o10','closed', now()-interval '5 days'),
('h16','o12','open', now()-interval '4 days'),
('h17','o12','closed', now()-interval '4 days'),
('h18','o14','open', now()-interval '3 days'),
('h19','o14','closed', now()-interval '3 days'),
('h20','o16','open', now()-interval '2 days'),
('h21','o16','closed', now()-interval '2 days'),
('h22','o18','open', now()-interval '2 days'),
('h23','o18','closed', now()-interval '2 days'),
('h24','o20','open', now()-interval '1 days'),
('h25','o20','closed', now()-interval '1 days');
