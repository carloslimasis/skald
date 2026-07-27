-- Built-in categories now accept their English spellings as aliases too, so
-- "-c delivery" and "-c entrega" both work regardless of interface language.
UPDATE categories SET aliases = 'entrega,entregas,delivery'          WHERE slug = 'delivery'      AND aliases = 'entrega,entregas';
UPDATE categories SET aliases = 'impacto,impact'                     WHERE slug = 'impact'        AND aliases = 'impacto';
UPDATE categories SET aliases = 'aprendizado,learning'               WHERE slug = 'learning'      AND aliases = 'aprendizado';
UPDATE categories SET aliases = 'colaboração,colaboracao,collaboration' WHERE slug = 'collaboration' AND aliases = 'colaboração,colaboracao';
