import json
data = json.load(open('C:/MyProjects/pranichealing-quality/frontend/public/models/anatomy/anatomy.json'))
print(list(data['anchors'].keys()) if 'anchors' in data else 'no anchors')