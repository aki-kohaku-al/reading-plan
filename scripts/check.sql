SELECT (SELECT count(*) FROM books) AS books, (SELECT count(*) FROM favorites) AS favorites;
DO $$
BEGIN
 IF EXISTS (SELECT FROM favorites f LEFT JOIN books b ON f.book_id=b.id
            WHERE b.id IS NULL OR f.page_no>b.total_pages)
 OR EXISTS (SELECT FROM books WHERE current_page>total_pages OR purchase_start>purchase_due)
 OR NOT EXISTS (SELECT FROM migrations WHERE name='migrations/001.sql')
 THEN RAISE EXCEPTION '整合性エラー'; END IF;
END $$;
