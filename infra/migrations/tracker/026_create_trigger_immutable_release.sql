CREATE TRIGGER immutable_release BEFORE UPDATE OR DELETE ON release_records FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
