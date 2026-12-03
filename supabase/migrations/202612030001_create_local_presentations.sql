create table if not exists public.local_presentations (
  id uuid primary key,
  title text not null,
  slides jsonb not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  constraint local_presentations_slides_valid check (
    case when jsonb_typeof(slides) = 'array'
      then jsonb_array_length(slides) between 1 and 100 and octet_length(slides::text) <= 2500000
      else false end
  )
);

alter table public.local_presentations enable row level security;
revoke all on public.local_presentations from anon, authenticated;
grant select on public.local_presentations to anon, authenticated;

drop policy if exists "local presentations readable" on public.local_presentations;
create policy "local presentations readable" on public.local_presentations
  for select to anon, authenticated using (true);
