CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- RESET DATABASE
DROP TABLE IF EXISTS book_genres CASCADE;
DROP TABLE IF EXISTS loans CASCADE;
DROP TABLE IF EXISTS books CASCADE;
DROP TABLE IF EXISTS authors CASCADE;
DROP TABLE IF EXISTS genres CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- CREATE TABLE Users
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    date_of_birth DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

-- CREATE TABLE Authors
CREATE TABLE IF NOT EXISTS authors (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    bio TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

-- CREATE TABLE Genres
CREATE TABLE IF NOT EXISTS genres (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

-- CREATE TABLE Books
CREATE TABLE IF NOT EXISTS books (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    min_age_restriction INT NOT NULL DEFAULT 0,
    cover_url VARCHAR(500) NOT NULL,
    author_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (author_id) REFERENCES authors(id) ON DELETE CASCADE
);

-- CREATE TABLE Book_genres
CREATE TABLE book_genres (
    book_id INT NOT NULL,
    genre_id INT NOT NULL,
    PRIMARY KEY (book_id, genre_id),
    FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
    FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE
);

-- CREATE TABLE Loans
CREATE TABLE loans (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    book_id INT NOT NULL,
    loan_date TIMESTAMP NOT NULL,
    due_date TIMESTAMP NOT NULL,
    duration INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
);

-- INSERT INTO users
INSERT INTO users (first_name, last_name, username, email, password, date_of_birth) 
VALUES 
    ('admin', 'admin', 'admin' ,'admin@mail.com', 'admin', '2000-10-10'),
    ('Joko', 'Window', 'jokwin' ,'jokowindow@mail.com', 'jokowindow', '1980-12-12'),
    ('Prabo', 'Wow', 'prawo', 'prabowow@mail.com', 'prabowow', '1990-11-11'),
    ('Gibran', 'Rakabooming', 'giboom', 'gibranrakabooming@mail.com', 'rakabooming', '1990-01-01'),
    ('Kaesang', 'Ngarep', 'kangarep','kaesangarep@mail.com', 'kaesangarep', '2000-02-02');

-- INSERT INTO authors
INSERT INTO authors (first_name, last_name, bio)
VALUES
    ('J.K','Kidding','Indonesian Author'),
    ('Prab','Owow','Jamaican Author'),
    ('Raka','Booming','Arab Author'),
    ('Pan','Ngarep','Sudan Author');


-- INSERT INTO genres
INSERT INTO genres (name, description)
VALUES
    ('Fantasy', 'Magical Elements'),
    ('Romance', 'Happy Romance'),
    ('Horror', 'Frighten, Scared'),
    ('Adventure', 'Joruney and quest'),
    ('NonFiction', 'Reality');

-- INSERT INTO books
INSERT INTO books (title, description, min_age_restriction, cover_url, author_id)
VALUES
    ('Happy Seventeen', 'Happy happy happy', 10, 'https://example.com/hp1.jpg',1),
    ('Mandilog', 'Resolusi revolusi', 15, 'https://example.com/hp2.jpg',2),
    ('Jekati48', 'Kamu terlihat bahagia', 19, 'https://example.com/hp3.jpg',3),
    ('Jokowindow', 'Sekarang kamu juga teristimewa', 20, 'https://example.com/hp4.jpg',4),
    ('Ganyang', 'fufufifafufufafa', 14, 'https://example.com/hp5.jpg',1);

-- INSERT INTO book genres
INSERT INTO book_genres (book_id, genre_id)
VALUES
    (1,1), (1,2), (1,3),
    (2,2), (2,3), (2,4),
    (3,3), (3,4), (3,5),
    (4,4), (4,5), (4,1),
    (5,2), (5,1), (5,4);

-- INSERT INTO Loans
INSERT INTO loans (user_id, book_id, loan_date, due_date, duration)
VALUES
    (1, 1, '2025-01-15 10:00:00', '2025-01-29 10:00:00', 14),
    (2, 3, '2025-01-20 11:00:00', '2025-02-03 11:00:00', 14),
    (3, 2, '2025-02-01 14:00:00', '2025-02-15 14:00:00', 14),
    (1, 5, '2025-02-10 09:00:00', '2025-02-24 09:00:00', 14),
    (2, 2, '2025-01-15 10:00:00', '2025-01-29 10:00:00', 14),
    (4, 4, '2025-01-20 11:00:00', '2025-02-03 11:00:00', 14),
    (3, 5, '2025-02-01 14:00:00', '2025-02-15 14:00:00', 14),
    (4, 4, '2025-02-10 09:00:00', '2025-02-24 09:00:00', 14);