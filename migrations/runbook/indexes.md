# Анализ индексов

## Статистика использования индексов

```sql
SELECT
    statio.relname as table_name,
    statio.indexrelname as index_name,
    statio.idx_blks_read,
    statio.idx_blks_hit,
    stat.idx_scan,
    pg_size_pretty(pg_relation_size(statio.indexrelid)) as index_size,
    ROUND(100.0 * idx_blks_hit / NULLIF(idx_blks_hit + idx_blks_read, 0), 2) as cache_ratio
FROM pg_statio_user_indexes statio
    JOIN pg_stat_user_indexes stat ON stat.indexrelid = statio.indexrelid;
```

- `idx_blks_read` - чтения блоков вне shared buffers.
- `idx_blks_hit` - попадания в shared buffers.
- `idx_scan` - количество поисков по индексу.
- `index_size` - размер индекса.
- `cache_ratio` - процент попаданий в shared buffers.

## Физическое состояние B-tree

```sql
create extension if not exists pgstattuple;
```

```sql
select
    tree_level,
    leaf_pages,
    free_percent,
    dead_tuple_percent,
    avg_leaf_density,
    leaf_fragmentation
from pgstatindex('public.trips4_pkey'),
pgstattuple('public.trips4_pkey');
```

- `tree_level` - уровень корня B-tree.
- `leaf_pages` - кол-вш листовых страниц.
- `free_percent` - процент свободного пространства.
- `dead_tuple_percent` - процент пространства, занятого записями, определёнными как мёртвые.
- `avg_leaf_density` - средняя заполненность листовых страниц.
- `leaf_fragmentation` - нарушение физического порядка листовых страниц, в процентах.

## Анализ проблемных индексов

```sql
SELECT
   tb.relname AS table_name,
   idx.relname AS index_name,
   pg_index.indisvalid AS can_use_in_select,
   pg_index.indisready AS can_check_constraint,
   pg_index.indislive AS in_delete_proccess
   FROM pg_index
        JOIN pg_class idx ON pg_index.indexrelid=idx.oid
        JOIN pg_class tb ON pg_index.indrelid=tb.oid
        WHERE idx.relname = 'trips_user_id_one_active_trip_key';
```

- `indisvalid` - индекс доступен для использования в запросах.
- `indisready` - индекс поддерживается при INSERT и UPDATE.
- `indislive` - индекс не находится в стадии удаления.