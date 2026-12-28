require 'tzinfo'

raise 'unexpected result' unless TZInfo::Timezone.get('Asia/Tokyo').utc_to_local(Time.utc(2025)).hour == 9
