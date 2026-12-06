CREATE TABLE IF NOT EXISTS public.contacts (
    id uuid PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    name varchar(255) NOT NULL,
    email varchar(255) NOT NULL,
    phone varchar(50),
    interest varchar(255) NOT NULL,
    message text NOT NULL,
    status varchar(50) NOT NULL DEFAULT 'unread',
    created_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS public.reports (
    id uuid PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    type varchar(50) NOT NULL,
    name varchar(255) NOT NULL,
    email varchar(255) NOT NULL,
    description text NOT NULL,
    status varchar(50) NOT NULL DEFAULT 'pending',
    created_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS public.subscribers (
    id uuid PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    email varchar(255) NOT NULL UNIQUE,
    status varchar(50) NOT NULL DEFAULT 'active',
    created_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS public.app_settings (
    key varchar(255) PRIMARY KEY,
    value jsonb NOT NULL,
    updated_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS public.user_activity (
    id uuid PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    user_id uuid REFERENCES public.users(id),
    action varchar(100) NOT NULL,
    ip_address varchar(50),
    user_agent text,
    created_at timestamp without time zone NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE public.users
    ADD COLUMN IF NOT EXISTS status varchar(50) NOT NULL DEFAULT 'active';

ALTER TABLE public.users
    DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE public.users
    ADD CONSTRAINT users_role_check
    CHECK (role IN ('user', 'admin', 'super_admin', 'guide', 'partner'));

ALTER TABLE public.reviews
    ADD COLUMN IF NOT EXISTS hotel_id uuid;

ALTER TABLE public.hotels
    ADD COLUMN IF NOT EXISTS views_count integer NOT NULL DEFAULT 0;

ALTER TABLE public.tour_packages
    ADD COLUMN IF NOT EXISTS type varchar(50) NOT NULL DEFAULT 'tour';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'reviews_hotel_id_fkey'
          AND conrelid = 'public.reviews'::regclass
    ) THEN
        ALTER TABLE public.reviews
            ADD CONSTRAINT reviews_hotel_id_fkey
            FOREIGN KEY (hotel_id) REFERENCES public.hotels(id) ON DELETE CASCADE;
    END IF;
END;
$$;

CREATE INDEX IF NOT EXISTS idx_contacts_status_created ON public.contacts(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_reports_status_created ON public.reports(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_subscribers_status ON public.subscribers(status);
CREATE INDEX IF NOT EXISTS idx_user_activity_user_created ON public.user_activity(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_reviews_hotel ON public.reviews(hotel_id);

CREATE OR REPLACE FUNCTION public.update_updated_at_column()
RETURNS trigger AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE
    target_table text;
BEGIN
    FOREACH target_table IN ARRAY ARRAY['contacts', 'reports', 'subscribers'] LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS update_%I_updated_at ON public.%I', target_table, target_table);
        EXECUTE format(
            'CREATE TRIGGER update_%I_updated_at BEFORE UPDATE ON public.%I FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column()',
            target_table, target_table
        );
    END LOOP;
END;
$$;
