-- Migration: PAT-01
-- Table: patient_profiles
-- Description: Extended health profile for patient users (1-to-1 with users)

IF NOT EXISTS (
    SELECT 1 FROM sys.tables WHERE name = 'patient_profiles'
)
BEGIN
    CREATE TABLE patient_profiles (
        profile_id                  UNIQUEIDENTIFIER    NOT NULL DEFAULT NEWID()     PRIMARY KEY,
        user_id                     UNIQUEIDENTIFIER    NOT NULL,
        nhi_id                      NVARCHAR(30)        NOT NULL,

        -- Physical attributes
        blood_group                 NVARCHAR(5)         NULL,       -- A+, B-, O+, AB+, etc.
        height                      FLOAT               NULL,       -- centimetres
        weight                      FLOAT               NULL,       -- kilograms

        -- Personal details
        occupation                  NVARCHAR(100)       NULL,
        marital_status              NVARCHAR(20)        NULL,       -- single, married, divorced, widowed

        -- Emergency contact
        emergency_contact_name      NVARCHAR(200)       NULL,
        emergency_contact_phone     NVARCHAR(20)        NULL,
        emergency_contact_relation  NVARCHAR(50)        NULL,

        -- Address (Bangladesh admin divisions)
        division                    NVARCHAR(50)        NULL,
        district                    NVARCHAR(50)        NULL,
        upazila                     NVARCHAR(50)        NULL,
        address_line                NVARCHAR(500)       NULL,

        -- Photo
        profile_photo_url           NVARCHAR(500)       NULL,

        created_at                  DATETIME2           NOT NULL DEFAULT GETDATE(),
        updated_at                  DATETIME2           NOT NULL DEFAULT GETDATE(),

        CONSTRAINT fk_patient_profiles_user
            FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE,

        CONSTRAINT uq_patient_profiles_user_id UNIQUE (user_id),
        CONSTRAINT uq_patient_profiles_nhi_id  UNIQUE (nhi_id)
    );

    CREATE INDEX idx_patient_profiles_nhi_id  ON patient_profiles(nhi_id);
    CREATE INDEX idx_patient_profiles_user_id ON patient_profiles(user_id);

    PRINT 'patient_profiles table created.';
END
ELSE
BEGIN
    PRINT 'patient_profiles table already exists — skipping.';
END
