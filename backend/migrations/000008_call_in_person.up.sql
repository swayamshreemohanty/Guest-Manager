-- Allow logging "told in person" next to phone-call outcomes.
ALTER TABLE call_logs DROP CONSTRAINT IF EXISTS call_logs_outcome_check;
ALTER TABLE call_logs ADD CONSTRAINT call_logs_outcome_check
    CHECK (outcome IN ('reached', 'in_person', 'no_answer', 'busy', 'wrong_number', 'call_back_later'));
