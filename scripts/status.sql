SELECT j.tenant,count(*) accepted,count(*) filter(where status='done') processed,
count(*) filter(where status<>'done') pending,count(*) filter(where status='retry') retrying,
count(*) filter(where status='terminal') terminal,
max(clock_timestamp()-received) filter(where status<>'done') oldest_unfinished,
avg(duration_us) mean_fold_us FROM journal j JOIN processing USING(tenant,conversation,pos) GROUP BY j.tenant;
