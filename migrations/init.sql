CREATE TABLE IF NOT EXISTS users
(
    id                BIGSERIAL PRIMARY KEY,
    email             VARCHAR(255) NOT NULL UNIQUE,
    phone             VARCHAR(30),
    password_hash     VARCHAR(500) NOT NULL,
    role              VARCHAR(30)  NOT NULL,
    status            VARCHAR(30)  NOT NULL DEFAULT 'active',
    is_email_verified BOOLEAN      NOT NULL DEFAULT FALSE,
    is_phone_verified BOOLEAN      NOT NULL DEFAULT FALSE,
    last_login_at     TIMESTAMP    NULL,
    created_at        TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMP    NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMP    NULL,

    CONSTRAINT uq_users_email UNIQUE (email),
    CONSTRAINT uq_users_phone UNIQUE (phone),

    CONSTRAINT chk_users_role CHECK (role IN ('candidate', 'employer', 'recruiter', 'admin')),
    CONSTRAINT chk_users_status CHECK (status IN ('active', 'blocked', 'pending_verification', 'deleted'))
);

CREATE INDEX IF NOT EXISTS idx_users_role ON users (role);
CREATE INDEX IF NOT EXISTS idx_users_status ON users (status);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users (created_at);


CREATE TABLE IF NOT EXISTS candidate_profiles
(
    id                BIGSERIAL PRIMARY KEY,
    user_id           BIGINT         NOT NULL,
    first_name        VARCHAR(100)   NOT NULL,
    last_name         VARCHAR(100)   NOT NULL,
    middle_name       VARCHAR(100),
    birth_date        DATE           NULL,
    gender            VARCHAR(20)    NULL,
    city              VARCHAR(150)   NULL,
    country           VARCHAR(150)   NULL,
    desired_position  VARCHAR(255)   NULL,
    experience_years  INT            NOT NULL DEFAULT 0,
    expected_salary   NUMERIC(14, 2) NULL,
    salary_currency   VARCHAR(10)    NULL,
    about             TEXT           NULL,
    is_profile_public BOOLEAN        NOT NULL DEFAULT TRUE,
    is_search_active  BOOLEAN        NOT NULL DEFAULT TRUE,
    photo_url         VARCHAR(500)   NULL,
    created_at        TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMP      NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_candidate_profiles_user
        FOREIGN KEY (user_id) REFERENCES users (id),

    CONSTRAINT uq_candidate_profiles_user UNIQUE (user_id),

    CONSTRAINT chk_candidate_profiles_gender
        CHECK (gender IN ('male', 'female', 'other') OR gender IS NULL),

    CONSTRAINT chk_candidate_profiles_experience_years
        CHECK (experience_years >= 0),

    CONSTRAINT chk_candidate_profiles_expected_salary
        CHECK (expected_salary >= 0 OR expected_salary IS NULL)
);

CREATE INDEX IF NOT EXISTS idx_candidate_profiles_city ON candidate_profiles (city);
CREATE INDEX IF NOT EXISTS idx_candidate_profiles_desired_position ON candidate_profiles (desired_position);
CREATE INDEX IF NOT EXISTS idx_candidate_profiles_is_profile_public ON candidate_profiles (is_profile_public);
CREATE INDEX IF NOT EXISTS idx_candidate_profiles_is_search_active ON candidate_profiles (is_search_active);

CREATE TABLE IF NOT EXISTS companies
(
    id                  BIGSERIAL PRIMARY KEY,
    name                VARCHAR(255) NOT NULL,
    slug                VARCHAR(255) NOT NULL,
    description         TEXT         NULL,
    website_url         VARCHAR(500) NULL,
    logo_url            VARCHAR(500) NULL,
    country             VARCHAR(150) NULL,
    city                VARCHAR(150) NULL,
    address             VARCHAR(500) NULL,
    verification_status VARCHAR(30)  NOT NULL DEFAULT 'pending',
    created_at          TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP    NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_companies_slug UNIQUE (slug),

    CONSTRAINT chk_companies_verification_status
        CHECK (verification_status IN ('pending', 'verified', 'rejected'))
);

CREATE INDEX IF NOT EXISTS idx_companies_name ON companies (name);
CREATE INDEX IF NOT EXISTS idx_companies_city ON companies (city);
CREATE INDEX IF NOT EXISTS idx_companies_verification_status ON companies (verification_status);

CREATE TABLE IF NOT EXISTS employer_profiles
(
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT       NOT NULL,
    company_id BIGINT       NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name  VARCHAR(100) NOT NULL,
    job_title  VARCHAR(150) NULL,
    created_at TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP    NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_employer_profiles_user
        FOREIGN KEY (user_id) REFERENCES users (id),

    CONSTRAINT fk_employer_profiles_company
        FOREIGN KEY (company_id) REFERENCES companies (id),

    CONSTRAINT uq_employer_profiles_user UNIQUE (user_id)
);

CREATE INDEX IF NOT EXISTS idx_employer_profiles_company_id ON employer_profiles (company_id);


CREATE TABLE IF NOT EXISTS vacancies
(
    id                 BIGSERIAL PRIMARY KEY,
    company_id         BIGINT         NOT NULL,
    created_by_user_id BIGINT         NOT NULL,
    title              VARCHAR(255)   NOT NULL,
    description        TEXT           NOT NULL,
    requirements       TEXT           NULL,
    responsibilities   TEXT           NULL,
    employment_type    VARCHAR(50)    NOT NULL,
    work_format        VARCHAR(50)    NOT NULL,
    experience_level   VARCHAR(50)    NOT NULL,
    city               VARCHAR(150)   NULL,
    country            VARCHAR(150)   NULL,
    salary_from        NUMERIC(14, 2) NULL,
    salary_to          NUMERIC(14, 2) NULL,
    salary_currency    VARCHAR(10)    NULL,
    status             VARCHAR(30)    NOT NULL DEFAULT 'draft',
    published_at       TIMESTAMP      NULL,
    archived_at        TIMESTAMP      NULL,
    created_at         TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMP      NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_vacancies_company
        FOREIGN KEY (company_id) REFERENCES companies (id),

    CONSTRAINT fk_vacancies_created_by_user
        FOREIGN KEY (created_by_user_id) REFERENCES users (id),

    CONSTRAINT chk_vacancies_status
        CHECK (status IN ('draft', 'moderation', 'published', 'archived', 'rejected')),

    CONSTRAINT chk_vacancies_employment_type
        CHECK (employment_type IN ('full_time', 'part_time', 'contract', 'internship', 'temporary')),

    CONSTRAINT chk_vacancies_work_format
        CHECK (work_format IN ('office', 'remote', 'hybrid')),

    CONSTRAINT chk_vacancies_experience_level
        CHECK (experience_level IN ('junior', 'middle', 'senior', 'lead', 'no_experience')),

    CONSTRAINT chk_vacancies_salary_range
        CHECK (
            (salary_from IS NULL OR salary_from >= 0) AND
            (salary_to IS NULL OR salary_to >= 0) AND
            (salary_from IS NULL OR salary_to IS NULL OR salary_from <= salary_to)
            )
);

CREATE INDEX IF NOT EXISTS idx_vacancies_company_id ON vacancies (company_id);
CREATE INDEX IF NOT EXISTS idx_vacancies_created_by_user_id ON vacancies (created_by_user_id);
CREATE INDEX IF NOT EXISTS idx_vacancies_status ON vacancies (status);
CREATE INDEX IF NOT EXISTS idx_vacancies_city ON vacancies (city);
CREATE INDEX IF NOT EXISTS idx_vacancies_experience_level ON vacancies (experience_level);
CREATE INDEX IF NOT EXISTS idx_vacancies_published_at ON vacancies (published_at);

CREATE TABLE IF NOT EXISTS applications
(
    id                BIGSERIAL PRIMARY KEY,
    vacancy_id        BIGINT      NOT NULL,
    candidate_user_id BIGINT      NOT NULL,
    resume_id         BIGINT      NULL,
    cover_letter      TEXT        NULL,
    status            VARCHAR(30) NOT NULL DEFAULT 'sent',
    applied_at        TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMP   NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_applications_vacancy
        FOREIGN KEY (vacancy_id) REFERENCES vacancies (id),

    CONSTRAINT fk_applications_candidate_user
        FOREIGN KEY (candidate_user_id) REFERENCES users (id),

    CONSTRAINT chk_applications_status
        CHECK (status IN ('sent', 'viewed', 'in_review', 'interview', 'rejected', 'hired')),

    CONSTRAINT uq_applications_vacancy_candidate UNIQUE (vacancy_id, candidate_user_id)
);

CREATE INDEX IF NOT EXISTS idx_applications_vacancy_id ON applications (vacancy_id);
CREATE INDEX IF NOT EXISTS idx_applications_candidate_user_id ON applications (candidate_user_id);
CREATE INDEX IF NOT EXISTS idx_applications_status ON applications (status);
CREATE INDEX IF NOT EXISTS idx_applications_applied_at ON applications (applied_at);

CREATE TABLE IF NOT EXISTS resumes
(
    id                   BIGSERIAL PRIMARY KEY,
    candidate_profile_id BIGINT       NOT NULL,
    title                VARCHAR(255) NOT NULL,
    summary              TEXT         NULL,
    file_url             VARCHAR(500) NULL,
    is_primary           BOOLEAN      NOT NULL DEFAULT FALSE,
    is_public            BOOLEAN      NOT NULL DEFAULT TRUE,
    status               VARCHAR(30)  NOT NULL DEFAULT 'draft',
    created_at           TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMP    NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_resumes_candidate_profile
        FOREIGN KEY (candidate_profile_id) REFERENCES candidate_profiles (id),

    CONSTRAINT chk_resumes_status
        CHECK (status IN ('draft', 'published', 'archived'))
);

CREATE INDEX IF NOT EXISTS idx_resumes_candidate_profile_id ON resumes (candidate_profile_id);
CREATE INDEX IF NOT EXISTS idx_resumes_is_primary ON resumes (is_primary);
CREATE INDEX IF NOT EXISTS idx_resumes_is_public ON resumes (is_public);
CREATE INDEX IF NOT EXISTS idx_resumes_status ON resumes (status);

CREATE UNIQUE INDEX IF NOT EXISTS uq_resumes_primary_per_candidate
    ON resumes (candidate_profile_id)
    WHERE is_primary = TRUE;


CREATE TABLE IF NOT EXISTS candidate_experiences
(
    id                   BIGSERIAL PRIMARY KEY,
    candidate_profile_id BIGINT       NOT NULL,
    company_name         VARCHAR(255) NOT NULL,
    position             VARCHAR(255) NOT NULL,
    employment_type      VARCHAR(50)  NULL,
    start_date           DATE         NOT NULL,
    end_date             DATE         NULL,
    is_current           BOOLEAN      NOT NULL DEFAULT FALSE,
    description          TEXT         NULL,
    created_at           TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMP    NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_candidate_experiences_candidate_profile
        FOREIGN KEY (candidate_profile_id) REFERENCES candidate_profiles (id),

    CONSTRAINT chk_candidate_experiences_employment_type
        CHECK (
            employment_type IN ('full_time', 'part_time', 'contract', 'internship', 'temporary')
                OR employment_type IS NULL
            ),

    CONSTRAINT chk_candidate_experiences_dates
        CHECK (
            end_date IS NULL OR start_date <= end_date
            )
);

CREATE INDEX IF NOT EXISTS idx_candidate_experiences_candidate_profile_id
    ON candidate_experiences (candidate_profile_id);

CREATE INDEX IF NOT EXISTS idx_candidate_experiences_company_name
    ON candidate_experiences (company_name);

CREATE INDEX IF NOT EXISTS idx_candidate_experiences_position
    ON candidate_experiences (position);


CREATE TABLE IF NOT EXISTS candidate_educations
(
    id                   BIGSERIAL PRIMARY KEY,
    candidate_profile_id BIGINT       NOT NULL,
    institution_name     VARCHAR(255) NOT NULL,
    faculty              VARCHAR(255) NULL,
    specialization       VARCHAR(255) NULL,
    degree               VARCHAR(100) NULL,
    start_date           DATE         NULL,
    end_date             DATE         NULL,
    description          TEXT         NULL,
    created_at           TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMP    NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_candidate_educations_candidate_profile
        FOREIGN KEY (candidate_profile_id) REFERENCES candidate_profiles (id),

    CONSTRAINT chk_candidate_educations_dates
        CHECK (
            start_date IS NULL OR end_date IS NULL OR start_date <= end_date
            )
);

CREATE INDEX IF NOT EXISTS idx_candidate_educations_candidate_profile_id
    ON candidate_educations (candidate_profile_id);

CREATE INDEX IF NOT EXISTS idx_candidate_educations_institution_name
    ON candidate_educations (institution_name);

CREATE TABLE IF NOT EXISTS candidate_skills
(
    id                   BIGSERIAL PRIMARY KEY,
    candidate_profile_id BIGINT        NOT NULL,
    skill_name           VARCHAR(150)  NOT NULL,
    level                VARCHAR(30)   NULL,
    experience_years     NUMERIC(4, 1) NULL,
    created_at           TIMESTAMP     NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMP     NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_candidate_skills_candidate_profile
        FOREIGN KEY (candidate_profile_id) REFERENCES candidate_profiles (id),

    CONSTRAINT chk_candidate_skills_level
        CHECK (
            level IN ('beginner', 'intermediate', 'advanced', 'expert')
                OR level IS NULL
            ),

    CONSTRAINT chk_candidate_skills_experience_years
        CHECK (
            experience_years IS NULL OR experience_years >= 0
            ),

    CONSTRAINT uq_candidate_skills_profile_skill
        UNIQUE (candidate_profile_id, skill_name)
);

CREATE INDEX IF NOT EXISTS idx_candidate_skills_candidate_profile_id
    ON candidate_skills (candidate_profile_id);

CREATE INDEX IF NOT EXISTS idx_candidate_skills_skill_name
    ON candidate_skills (skill_name);


CREATE TABLE IF NOT EXISTS notifications
(
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT       NOT NULL,
    type                VARCHAR(50)  NOT NULL,
    title               VARCHAR(255) NOT NULL,
    message             TEXT         NOT NULL,
    is_read             BOOLEAN      NOT NULL DEFAULT FALSE,
    related_entity_type VARCHAR(50)  NULL,
    related_entity_id   BIGINT       NULL,
    created_at          TIMESTAMP    NOT NULL DEFAULT NOW(),
    read_at             TIMESTAMP    NULL,

    CONSTRAINT fk_notifications_user
        FOREIGN KEY (user_id) REFERENCES users (id),

    CONSTRAINT chk_notifications_type
        CHECK (
            type IN (
                     'application_created',
                     'application_status_changed',
                     'vacancy_published',
                     'vacancy_rejected',
                     'system'
                )
            )
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications (user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_is_read ON notifications (is_read);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications (created_at);

CREATE TABLE IF NOT EXISTS content_pages
(
    id               BIGSERIAL PRIMARY KEY,
    slug             VARCHAR(255) NOT NULL,
    language_code    VARCHAR(10)  NOT NULL,
    title            VARCHAR(255) NOT NULL,
    content          TEXT         NOT NULL,
    meta_title       VARCHAR(255) NULL,
    meta_description VARCHAR(500) NULL,
    status           VARCHAR(30)  NOT NULL DEFAULT 'draft',
    published_at     TIMESTAMP    NULL,
    created_at       TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMP    NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_content_pages_slug_lang UNIQUE (slug, language_code),

    CONSTRAINT chk_content_pages_status
        CHECK (status IN ('draft', 'published', 'archived'))
);

CREATE INDEX IF NOT EXISTS idx_content_pages_slug ON content_pages (slug);
CREATE INDEX IF NOT EXISTS idx_content_pages_language_code ON content_pages (language_code);
CREATE INDEX IF NOT EXISTS idx_content_pages_status ON content_pages (status);


CREATE TABLE IF NOT EXISTS admin_audit_logs
(
    id            BIGSERIAL PRIMARY KEY,
    admin_user_id BIGINT      NOT NULL,
    action_type   VARCHAR(50) NOT NULL,
    entity_type   VARCHAR(50) NOT NULL,
    entity_id     BIGINT      NOT NULL,
    old_value     JSONB       NULL,
    new_value     JSONB       NULL,
    comment       TEXT        NULL,
    created_at    TIMESTAMP   NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_admin_audit_logs_admin_user
        FOREIGN KEY (admin_user_id) REFERENCES users (id)
);

CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_admin_user_id
    ON admin_audit_logs (admin_user_id);

CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_entity
    ON admin_audit_logs (entity_type, entity_id);

CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_action_type
    ON admin_audit_logs (action_type);

CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_created_at
    ON admin_audit_logs (created_at);


CREATE TABLE IF NOT EXISTS chats
(
    id                 BIGSERIAL PRIMARY KEY,
    application_id     BIGINT      NOT NULL,
    chat_type          VARCHAR(30) NOT NULL DEFAULT 'application',
    created_by_user_id BIGINT      NOT NULL,
    created_at         TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMP   NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_chats_application
        FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,

    CONSTRAINT fk_chats_created_by_user
        FOREIGN KEY (created_by_user_id) REFERENCES users (id),

    CONSTRAINT chk_chats_chat_type
        CHECK (chat_type IN ('application')),

    CONSTRAINT uq_chats_application UNIQUE (application_id)
);

CREATE INDEX IF NOT EXISTS idx_chats_application_id ON chats (application_id);
CREATE INDEX IF NOT EXISTS idx_chats_created_by_user_id ON chats (created_by_user_id);
CREATE INDEX IF NOT EXISTS idx_chats_created_at ON chats (created_at);


CREATE TABLE IF NOT EXISTS chat_participants
(
    id                   BIGSERIAL PRIMARY KEY,
    chat_id              BIGINT      NOT NULL,
    user_id              BIGINT      NOT NULL,
    participant_role     VARCHAR(30) NOT NULL,
    last_read_message_id BIGINT      NULL,
    joined_at            TIMESTAMP   NOT NULL DEFAULT NOW(),
    created_at           TIMESTAMP   NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_chat_participants_chat
        FOREIGN KEY (chat_id) REFERENCES chats (id) ON DELETE CASCADE,

    CONSTRAINT fk_chat_participants_user
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,

    CONSTRAINT chk_chat_participants_role
        CHECK (participant_role IN ('candidate', 'employer', 'recruiter')),

    CONSTRAINT uq_chat_participants_chat_user UNIQUE (chat_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_chat_participants_chat_id ON chat_participants (chat_id);
CREATE INDEX IF NOT EXISTS idx_chat_participants_user_id ON chat_participants (user_id);


CREATE TABLE IF NOT EXISTS chat_messages
(
    id              BIGSERIAL PRIMARY KEY,
    chat_id         BIGINT      NOT NULL,
    sender_user_id  BIGINT      NOT NULL,
    message_type    VARCHAR(30) NOT NULL DEFAULT 'text',
    message_text    TEXT        NOT NULL,
    is_edited       BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP   NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMP   NULL,

    CONSTRAINT fk_chat_messages_chat
        FOREIGN KEY (chat_id) REFERENCES chats (id) ON DELETE CASCADE,

    CONSTRAINT fk_chat_messages_sender_user
        FOREIGN KEY (sender_user_id) REFERENCES users (id),

    CONSTRAINT chk_chat_messages_type
        CHECK (message_type IN ('text')),

    CONSTRAINT chk_chat_messages_text_not_empty
        CHECK (length(trim(message_text)) > 0)
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_chat_id ON chat_messages (chat_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_sender_user_id ON chat_messages (sender_user_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_created_at ON chat_messages (created_at);
CREATE INDEX IF NOT EXISTS idx_chat_messages_chat_id_created_at ON chat_messages (chat_id, created_at);


ALTER TABLE applications
    ADD CONSTRAINT fk_applications_resume
        FOREIGN KEY (resume_id) REFERENCES resumes(id);