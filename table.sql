create users table(
    "id" serial primary key,
    "name" varchar(50) not null,
    "surname" varchar(50) not null,
    "email" varchar(100) not null,
    "phone" varchar(50) not null,
    "address" varchar(250) not null
);

create categories table(   
    "name" varchar(100) not null,
     "id" serial primary key
);


create reports table (
    "id" serial primary key,
    "day" varchar(50) not null,
    "daily" varchar(50) not null,
    "monthly" varchar(50) not null,
    "years" varchar(50) not null
);


create expenses table(
    "id" serial primary key,
    "user_id" int not null,
    "category_id" int not null,
    "report_id" int not null,
    "amount" decimal(10,2) not null,
    constraint fk_expenses_category_id
        foreign key("category_id")
            references categories("id")
            on delete cascade
            on update cascade,
    constraint fk_expenses_report_id
        foreign key ("report_id")
            references reports("id")
            on delete cascade
            on update cascade,
   constraint fk_expenses_user_id
        foreign key ("user_id")
            references users("id")
            on delete cascade
            on update cascade
);


