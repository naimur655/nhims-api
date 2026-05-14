-- Migration: PAT-01
-- Table: patient_profiles
-- Description: Extended health profile for patient users (1-to-1 with users)
-- Note: This migration documents the existing table schema (already created).

IF NOT EXISTS (
    SELECT 1 FROM sys.tables WHERE name = 'patient_profiles'
)
BEGIN
    CREATE TABLE patient_profiles (
        profile_id                  UNIQUEIDENTIFIER    NOT NULL DEFAULT NEWID()     PRIMARY KEY,
        user_id                     UNIQUEIDENTIFIER    NOT NULL,

        -- Physical attributes
        blood_type                  VARCHAR(10)         NOT NULL DEFAULT '',
        height_cm                   DECIMAL(5,2)        NULL,
        weight_kg                   DECIMAL(5,2)        NULL,

        -- Address
        address                     NVARCHAR(MAX)       NULL,
        division                    NVARCHAR(200)       NULL,
        district                    NVARCHAR(200)       NULL,
        upazila                     NVARCHAR(200)       NULL,

        -- Emergency contact
        emergency_contact_name      NVARCHAR(400)       NULL,
        emergency_contact_phone     VARCHAR(20)         NULL,

        -- Other
        insurance_id                VARCHAR(100)        NULL,
        occupation                  NVARCHAR(400)       NULL,

        created_at                  DATETIME2           NOT NULL DEFAULT GETDATE(),
        updated_at                  DATETIME2           NOT NULL DEFAULT GETDATE(),

        CONSTRAINT fk_patient_profiles_user
            FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE,

        CONSTRAINT uq_patient_profiles_user_id UNIQUE (user_id)
    );

    PRINT 'patient_profiles table created.';
END
ELSE
BEGIN
    PRINT 'patient_profiles table already exists — skipping.';
END
