CREATE TABLE tbl_files (
  id INT PRIMARY KEY,
  user_id INT REFERENCES public.tbl_users(id),
  file_chunk JSONB
);
