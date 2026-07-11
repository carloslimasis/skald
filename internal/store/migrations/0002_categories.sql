-- User-managed categories. Seeded with skald's built-in set so existing
-- databases keep working unchanged; aliases are comma-separated.
CREATE TABLE categories (
    slug     TEXT PRIMARY KEY,
    label    TEXT NOT NULL,
    position INTEGER NOT NULL,
    aliases  TEXT NOT NULL DEFAULT ''
);

INSERT INTO categories (slug, label, position, aliases) VALUES
    ('delivery',      'Entregas & Projetos',      0, 'entrega,entregas'),
    ('impact',        'Impacto & Métricas',       1, 'impacto'),
    ('learning',      'Aprendizado & Skills',     2, 'aprendizado'),
    ('collaboration', 'Colaboração & Liderança',  3, 'colaboração,colaboracao');
