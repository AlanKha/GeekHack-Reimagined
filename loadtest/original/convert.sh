#!/bin/sh
# Runs inside the pg container: copies the benchmark data into the original schema (database "orig").
set -e
P="psql -U geekhack -v ON_ERROR_STOP=1 -q"
cp_() { $P -d geekhack -c "copy ($1) to stdout" | $P -d orig -c "copy $2 from stdin"; }
cp_ "select id, created_at, created_at, username, email, password_hash, coalesce(signature,''), 'user', created_at, created_at, true, post_count, thread_count, 0 from users" "users(id,created_at,updated_at,username,email,password,signature,role,last_seen,joined_at,is_active,post_count,thread_count,reputation_score)"
cp_ "select id, now(), now(), name, description, slug, thread_count, post_count, now(), position, true from categories" "categories(id,created_at,updated_at,name,description,slug,thread_count,post_count,last_activity,display_order,is_active)"
cp_ "select t.id, t.created_at, t.created_at, t.title, p.content, t.author_id, t.category_id, t.view_count, t.last_post_number, t.reply_count, t.locked, t.pinned, true, t.last_activity_at, 0, t.last_poster_id from threads t join posts p on p.thread_id=t.id and p.post_number=1 where t.deleted_at is null" "threads(id,created_at,updated_at,title,content,user_id,category_id,views,post_count,reply_count,locked,pinned,is_active,last_activity,last_post_id,last_post_user_id)"
cp_ "select id, created_at, created_at, content, author_id, thread_id, false, post_number, 0, 0 from posts where deleted_at is null" "posts(id,created_at,updated_at,content,user_id,thread_id,is_deleted,post_number,reaction_count,like_count)"
$P -d orig -c 'vacuum analyze'
$P -d orig -tc 'select (select count(*) from posts), (select count(*) from threads), (select count(*) from users)'
