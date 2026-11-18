CREATE TRIGGER immutable_attempt BEFORE UPDATE OR DELETE ON fix_attempts FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
