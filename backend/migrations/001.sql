CREATE TABLE books (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 title text NOT NULL CHECK (char_length(btrim(title)) BETWEEN 1 AND 300),
 author text CHECK(length(author)<=300),
 wanted_on date, reason text CHECK(length(reason)<=5000),
 purchase_start date, purchase_due date CHECK(purchase_due>=purchase_start), release_on date,
 purchase_status text NOT NULL DEFAULT 'wish' CHECK(purchase_status IN ('wish','owned','skip')),
 reading_status text NOT NULL DEFAULT 'unread' CHECK(reading_status IN ('unread','reading','finished','paused')),
 total_pages integer CHECK(total_pages>0),
 current_page integer NOT NULL DEFAULT 0 CHECK(current_page>=0 AND current_page<=total_pages),
 synopsis text CHECK(length(synopsis)<=20000), review text CHECK(length(review)<=20000),
 finished_on date CHECK(finished_on IS NULL OR reading_status='finished'),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 version bigint NOT NULL DEFAULT 1,
 CHECK(reading_status!='unread' OR current_page=0),
 CHECK(reading_status!='finished' OR current_page=total_pages)
);
CREATE TABLE favorites (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 book_id bigint NOT NULL REFERENCES books ON DELETE CASCADE,
 page_no integer CHECK(page_no>0), scene text CHECK(length(scene)<=5000),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 version bigint NOT NULL DEFAULT 1,
 CHECK(page_no IS NOT NULL OR btrim(coalesce(scene,''))!='')
);
CREATE INDEX purchase ON books(purchase_status,purchase_due,purchase_start,id DESC);
CREATE INDEX recent ON books(updated_at,id);
CREATE INDEX pages ON favorites(book_id,page_no,id);
