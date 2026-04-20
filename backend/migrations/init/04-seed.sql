-- Seed данные: категории + минимальный набор товаров для проверки каталога.
-- В реальной системе наполнение делается админом через admin-web.

INSERT INTO categories (id, name, slug) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Гитары', 'guitars'),
    ('22222222-2222-2222-2222-222222222222', 'Клавишные', 'keyboards'),
    ('33333333-3333-3333-3333-333333333333', 'Ударные', 'drums'),
    ('44444444-4444-4444-4444-444444444444', 'Звук и студия', 'audio')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO products (category_id, sku, name, brand, description, price, stock, attrs) VALUES
    ('11111111-1111-1111-1111-111111111111', 'GT-YMH-FG800', 'Yamaha FG800', 'Yamaha',
     'Акустическая гитара с верхней декой из массива ели.', 32990.00, 15,
     '{"type":"acoustic","strings":6,"body":"dreadnought"}'::jsonb),
    ('11111111-1111-1111-1111-111111111111', 'GT-FND-STRAT', 'Fender Player Stratocaster', 'Fender',
     'Культовая электрогитара с 3-мя сингловыми звукоснимателями.', 84990.00, 7,
     '{"type":"electric","strings":6,"pickups":"SSS"}'::jsonb),
    ('11111111-1111-1111-1111-111111111111', 'GT-IBZ-GSR200', 'Ibanez GSR200', 'Ibanez',
     'Бюджетная бас-гитара для начинающих.', 27500.00, 12,
     '{"type":"bass","strings":4}'::jsonb),
    ('22222222-2222-2222-2222-222222222222', 'KB-YMH-P125', 'Yamaha P-125', 'Yamaha',
     '88-клавишное цифровое пианино со взвешенной клавиатурой.', 69990.00, 5,
     '{"keys":88,"weighted":true}'::jsonb),
    ('22222222-2222-2222-2222-222222222222', 'KB-CSI-MIDIFLY', 'Casio Midifly 61', 'Casio',
     'Синтезатор с 61 клавишей и 600 тембрами.', 18990.00, 20,
     '{"keys":61,"weighted":false}'::jsonb),
    ('33333333-3333-3333-3333-333333333333', 'DR-RLD-TD1', 'Roland TD-1DMK', 'Roland',
     'Электронная барабанная установка для дома.', 62900.00, 4,
     '{"electronic":true,"pads":8}'::jsonb),
    ('44444444-4444-4444-4444-444444444444', 'AU-SHR-SM58', 'Shure SM58', 'Shure',
     'Легендарный динамический вокальный микрофон.', 12500.00, 30,
     '{"type":"dynamic","connector":"XLR"}'::jsonb),
    ('44444444-4444-4444-4444-444444444444', 'AU-FCS-2I2', 'Focusrite Scarlett 2i2', 'Focusrite',
     'USB аудиоинтерфейс с двумя комбо-входами.', 21500.00, 10,
     '{"channels":2,"connector":"USB"}'::jsonb)
ON CONFLICT (sku) DO NOTHING;
