"""Usage: python3 verify.py RELEASE.json | reads current ConfigMaps via kubectl."""
import json, subprocess, sys
def project(values, keys):
    return {k: values[k] for k in keys}
if __name__ == '__main__':
    release = json.load(open(sys.argv[1]))
    failed = False
    for ns in ('nginx-a', 'nginx-b'):
        for name, keys in [('nginx-config', ['default.conf']), ('apollo-java-options', ['jvm.options', 'logging.properties'])]:
            cm = json.loads(subprocess.check_output(['kubectl','-n',ns,'get','cm',name,'-o','json']))
            ok = all(cm.get('data', {}).get(k) == v for k,v in project(release['configurations'],keys).items())
            print(release['releaseKey'], ns, name, 'MATCH' if ok else 'DRIFT')
            failed |= not ok
    sys.exit(int(failed))
