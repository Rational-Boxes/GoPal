SELECT line FROM (
SELECT 'col ' || c.relname || ' ' || lpad(a.attnum::text, 2, '0') || ' ' || a.attname || ' ' || format_type(a.atttypid, a.atttypmod) || CASE WHEN a.attnotnull THEN ' not null' ELSE '' END || COALESCE(' default ' || pg_get_expr(d.adbin, d.adrelid), '') AS line
FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid JOIN pg_namespace n ON n.oid = c.relnamespace LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
WHERE c.relname IN ('users', 'users_field_data', 'user__roles', 'users_data') AND c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped AND n.nspname = current_schema()
UNION ALL
SELECT 'con ' || cl.relname || ' ' || co.conname || ' ' || pg_get_constraintdef(co.oid) FROM pg_constraint co JOIN pg_class cl ON cl.oid = co.conrelid JOIN pg_namespace n ON n.oid = cl.relnamespace
WHERE cl.relname IN ('users', 'users_field_data', 'user__roles', 'users_data') AND n.nspname = current_schema()
UNION ALL
SELECT 'idx ' || tablename || ' ' || indexname || ' ' || replace(indexdef, schemaname || '.', '') FROM pg_indexes WHERE tablename IN ('users', 'users_field_data', 'user__roles', 'users_data') AND schemaname = current_schema()
) x ORDER BY line;
